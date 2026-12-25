package privacyfilter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
	"github.com/NeoLabs-Systems/neorouter/internal/privacyfilter/onnxrt"
)

// The real privacy-filter loader: download the weights from Hugging Face into
// DATA_DIR/models (the layout existing installs already have), tokenise with
// the model's own tokenizer.json, run the ONNX session and turn its per-token
// logits into entity spans.
//
// Nothing here runs in a normal test: without the ~900 MB weights and the ONNX
// Runtime library the loader reports a clear error and the shield falls back to
// its pattern detectors.

// privacyModelBaseURL is where the model files come from.
const privacyModelBaseURL = "https://huggingface.co/" + PrivacyModelID + "/resolve/main/"

// privacyModelFiles are the files the pipeline needs, in download order.
func privacyModelFiles() []string {
	return []string{
		"config.json",
		"tokenizer.json",
		"onnx/model_" + PrivacyModelDType + ".onnx",
		"onnx/model_" + PrivacyModelDType + ".onnx_data",
	}
}

// loadONNX is the default loader.
func (m *Model) loadONNX(ctx context.Context, progress func(float64)) (Pipeline, error) {
	if !onnxrt.HasRuntime() {
		return nil, fmt.Errorf("privacy filter: the ONNX Runtime library is not installed")
	}
	dir := m.ModelDir()
	if err := downloadPrivacyModel(ctx, dir, progress); err != nil {
		return nil, err
	}
	tokenizer, err := LoadTokenizer(filepath.Join(dir, "tokenizer.json"))
	if err != nil {
		return nil, fmt.Errorf("privacy filter: load tokenizer: %w", err)
	}
	api, err := onnxrt.Load()
	if err != nil {
		return nil, err
	}
	session, err := api.NewSession(filepath.Join(dir, "onnx", "model_"+PrivacyModelDType+".onnx"))
	if err != nil {
		return nil, fmt.Errorf("privacy filter: load privacy model: %w", err)
	}
	labels, err := loadPrivacyLabels(filepath.Join(dir, "config.json"))
	if err != nil {
		session.Close()
		return nil, err
	}
	return &onnxPipeline{session: session, tokenizer: tokenizer, labels: labels}, nil
}

// loadPrivacyLabels is config.json id2label: the model's 33 label names.
func loadPrivacyLabels(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("privacy filter: read config.json: %w", err)
	}
	var config struct {
		ID2Label map[string]string `json:"id2label"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, fmt.Errorf("privacy filter: decode config.json: %w", err)
	}
	if len(config.ID2Label) == 0 {
		return nil, fmt.Errorf("privacy filter: config.json carries no id2label")
	}
	labels := make([]string, len(config.ID2Label))
	for id, label := range config.ID2Label {
		var index int
		if _, err := fmt.Sscanf(id, "%d", &index); err != nil || index < 0 || index >= len(labels) {
			return nil, fmt.Errorf("privacy filter: config.json label id %q", id)
		}
		labels[index] = label
	}
	return labels, nil
}

// downloadPrivacyModel fetches every file that is not there yet. progress
// receives the fraction over all files.
func downloadPrivacyModel(ctx context.Context, dir string, progress func(float64)) error {
	if err := os.MkdirAll(filepath.Join(dir, "onnx"), 0o755); err != nil {
		return fmt.Errorf("privacy filter: create model directory: %w", err)
	}
	client := privacyDownloadClient()
	totals := map[string]int64{}
	loadedBytes := map[string]int64{}
	var mu sync.Mutex
	report := func(file string, loaded, total int64) {
		if progress == nil {
			return
		}
		mu.Lock()
		totals[file] = total
		loadedBytes[file] = loaded
		var sumLoaded, sumTotal int64
		for name, total := range totals {
			sumTotal += total
			sumLoaded += loadedBytes[name]
		}
		mu.Unlock()
		if sumTotal > 0 {
			progress(float64(sumLoaded) / float64(sumTotal))
		}
	}
	for _, name := range privacyModelFiles() {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if info, err := os.Stat(target); err == nil && info.Size() > 0 {
			report(name, info.Size(), info.Size())
			continue
		}
		if err := downloadFile(ctx, client, privacyModelBaseURL+name, target, func(loaded, total int64) {
			report(name, loaded, total)
		}); err != nil {
			return err
		}
	}
	return nil
}

// downloadStall is how long a model download may receive nothing.
const downloadStall = 60 * time.Second

// privacyDownloadClient fetches the model files. It has no total timeout (a
// zero in the options would mean 30 seconds): downloadFile ends a stalled one.
func privacyDownloadClient() *http.Client {
	client := ssrf.NewClient(ssrf.Options{})
	client.Timeout = 0
	return client
}

// downloadFile writes one file atomically, reporting progress.
func downloadFile(ctx context.Context, client *http.Client, url, target string, report func(loaded, total int64)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stall := time.AfterFunc(downloadStall, cancel)
	defer stall.Stop()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("privacy filter: download %s: %w", url, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("privacy filter: download %s: %w", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("privacy filter: download %s: HTTP %d", url, response.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("privacy filter: create directory: %w", err)
	}
	temporary := target + ".part"
	file, err := os.Create(temporary)
	if err != nil {
		return fmt.Errorf("privacy filter: create %s: %w", target, err)
	}
	total := response.ContentLength
	var written int64
	buffer := make([]byte, 1<<20)
	for {
		read, readErr := response.Body.Read(buffer)
		if read > 0 {
			stall.Reset(downloadStall)
			if _, err := file.Write(buffer[:read]); err != nil {
				file.Close()
				os.Remove(temporary)
				return fmt.Errorf("privacy filter: write %s: %w", target, err)
			}
			written += int64(read)
			report(written, total)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			file.Close()
			os.Remove(temporary)
			return fmt.Errorf("privacy filter: download %s: %w", url, readErr)
		}
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("privacy filter: close %s: %w", target, err)
	}
	if err := os.Rename(temporary, target); err != nil {
		return fmt.Errorf("privacy filter: rename %s: %w", target, err)
	}
	return nil
}

// onnxPipeline is the loaded model.
type onnxPipeline struct {
	session   *onnxrt.Session
	tokenizer *Tokenizer
	labels    []string
}

// Dispose frees the ONNX session.
func (p *onnxPipeline) Dispose() error { return p.session.Close() }

// Classify tokenises the text, runs the model and aggregates the per-token labels
// into entity spans (aggregation_strategy "simple").
func (p *onnxPipeline) Classify(ctx context.Context, text string) ([]RawEntity, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	tokens := p.tokenizer.Encode(text)
	if len(tokens) == 0 {
		return nil, nil
	}
	inputIDs := make([]int64, len(tokens))
	attention := make([]int64, len(tokens))
	for index, token := range tokens {
		inputIDs[index] = int64(token.ID)
		attention[index] = 1
	}
	logits, dims, err := p.session.RunSequence(inputIDs, attention)
	if err != nil {
		return nil, err
	}
	if len(dims) != 3 || int(dims[1]) != len(tokens) || int(dims[2]) != len(p.labels) {
		return nil, fmt.Errorf("privacy filter: unexpected model output shape %v", dims)
	}
	width := len(p.labels)
	best := make([]int, len(tokens))
	scores := make([]float64, len(tokens))
	for token := range tokens {
		row := logits[token*width : (token+1)*width]
		bestIndex, bestScore := 0, math.Inf(-1)
		for index, value := range row {
			if float64(value) > bestScore {
				bestIndex, bestScore = index, float64(value)
			}
		}
		// Softmax probability of the winning label.
		total := 0.0
		for _, value := range row {
			total += math.Exp(float64(value) - bestScore)
		}
		best[token] = bestIndex
		scores[token] = 1 / total
	}
	return aggregateEntities(text, tokens, best, scores, p.labels), nil
}

// aggregateEntities groups consecutive tokens of the same entity type
// (aggregation_strategy "simple").
func aggregateEntities(text string, tokens []Token, labels []int, scores []float64, names []string) []RawEntity {
	entities := []RawEntity{}
	type group struct {
		kind  string
		start int
		end   int
		score float64
		count int
		open  bool
	}
	current := group{}
	closeGroup := func() {
		if !current.open {
			return
		}
		value := ""
		if current.start < current.end && current.end <= len(text) {
			value = text[current.start:current.end]
		}
		entities = append(entities, RawEntity{
			EntityGroup: current.kind,
			Entity:      current.kind,
			Word:        value,
			Score:       current.score / float64(current.count),
		})
		current = group{}
	}
	for index, token := range tokens {
		label := names[labels[index]]
		if label == "O" || len(label) < 2 || label[1] != '-' {
			closeGroup()
			continue
		}
		prefix, kind := label[0], label[2:]
		switch prefix {
		case 'S':
			closeGroup()
			current = group{kind: kind, start: token.Start, end: token.End, score: scores[index], count: 1, open: true}
			closeGroup()
		case 'B':
			closeGroup()
			current = group{kind: kind, start: token.Start, end: token.End, score: scores[index], count: 1, open: true}
		case 'I', 'E':
			if current.open && current.kind == kind {
				current.end = token.End
				current.score += scores[index]
				current.count++
			} else {
				closeGroup()
				current = group{kind: kind, start: token.Start, end: token.End, score: scores[index], count: 1, open: true}
			}
			if prefix == 'E' {
				closeGroup()
			}
		default:
			closeGroup()
		}
	}
	closeGroup()
	return entities
}
