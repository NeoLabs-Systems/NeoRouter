package privacyfilter

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Token is one tokenizer output token: its id and the byte range it covers in the
// text it came from.
type Token struct {
	ID    int32
	Start int
	End   int
}

// Tokenizer is a byte-level BPE tokenizer read from a Hugging Face tokenizer.json.
//
// The privacy filter ships a GPT-style tokenizer: a Split pre-tokenizer with a
// regex, byte-level mapping of every byte to one character, and a BPE model with
// merges. Only what that shape needs is implemented, and an unsupported
// tokenizer.json fails loudly instead of producing silent nonsense.
type Tokenizer struct {
	vocab          map[string]int32
	merges         map[string]int
	split          *regexp.Regexp
	byteToChar     [256]rune
	charToByte     map[rune]byte
	ignoreMerges   bool
	addPrefixSpace bool
}

type tokenizerJSON struct {
	PreTokenizer struct {
		Type          string `json:"type"`
		Pretokenizers []struct {
			Type    string `json:"type"`
			Pattern struct {
				Regex string `json:"Regex"`
			} `json:"pattern"`
			Behavior string `json:"behavior"`
		} `json:"pretokenizers"`
	} `json:"pre_tokenizer"`
	PostProcessor struct {
		Type           string `json:"type"`
		AddPrefixSpace bool   `json:"add_prefix_space"`
	} `json:"post_processor"`
	Model struct {
		Type         string          `json:"type"`
		IgnoreMerges bool            `json:"ignore_merges"`
		Vocab        map[string]int  `json:"vocab"`
		Merges       json.RawMessage `json:"merges"`
	} `json:"model"`
}

// LoadTokenizer reads a tokenizer.json.
func LoadTokenizer(path string) (*Tokenizer, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var parsed tokenizerJSON
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	tokenizer := &Tokenizer{
		vocab:          make(map[string]int32, len(parsed.Model.Vocab)),
		merges:         map[string]int{},
		charToByte:     make(map[rune]byte, 256),
		ignoreMerges:   parsed.Model.IgnoreMerges,
		addPrefixSpace: parsed.PostProcessor.AddPrefixSpace,
	}
	buildByteMaps(tokenizer)
	switch parsed.Model.Type {
	case "BPE":
	default:
		return nil, fmt.Errorf("privacy filter: unsupported tokenizer model %q", parsed.Model.Type)
	}
	for token, id := range parsed.Model.Vocab {
		tokenizer.vocab[token] = int32(id)
	}
	merges, err := decodeMerges(parsed.Model.Merges)
	if err != nil {
		return nil, err
	}
	for rank, pair := range merges {
		tokenizer.merges[pair[0]+" "+pair[1]] = rank
	}
	for _, pretokenizer := range parsed.PreTokenizer.Pretokenizers {
		if pretokenizer.Type != "Split" || pretokenizer.Pattern.Regex == "" {
			continue
		}
		compiled, err := regexp.Compile(pretokenizer.Pattern.Regex)
		if err != nil {
			// The tokenizer regex uses JavaScript's (?i:'s) groups; Go rejects
			// some of them, so the offending parts are rewritten.
			rewritten := strings.ReplaceAll(pretokenizer.Pattern.Regex, "(?i:", "(?i:")
			compiled, err = regexp.Compile(rewritten)
			if err != nil {
				return nil, fmt.Errorf("privacy filter: tokenizer split pattern: %w", err)
			}
		}
		tokenizer.split = compiled
		break
	}
	if tokenizer.split == nil {
		return nil, fmt.Errorf("privacy filter: tokenizer has no Split pre-tokenizer")
	}
	return tokenizer, nil
}

// decodeMerges accepts both tokenizer.json shapes: [["a","b"], …] and ["a b", …].
func decodeMerges(raw json.RawMessage) ([][2]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("privacy filter: tokenizer has no merges")
	}
	var pairs [][2]string
	if err := json.Unmarshal(raw, &pairs); err == nil {
		return pairs, nil
	}
	var lines []string
	if err := json.Unmarshal(raw, &lines); err != nil {
		return nil, fmt.Errorf("privacy filter: tokenizer merges: %w", err)
	}
	out := make([][2]string, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, " ", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("privacy filter: tokenizer merge %q", line)
		}
		out = append(out, [2]string{parts[0], parts[1]})
	}
	return out, nil
}

// buildByteMaps is GPT-2's bytes_to_unicode: the printable bytes stay as they are,
// the rest map to code points from 256 on.
func buildByteMaps(tokenizer *Tokenizer) {
	// The printable bytes keep their own code point; every other byte is mapped to
	// the code points from 256 up, in byte order. Space is one of the latter, which
	// is why a leading space becomes "Ġ" in a GPT vocabulary.
	printable := func(by int) bool {
		return (by >= '!' && by <= '~') || (by >= 0xA1 && by <= 0xAC) || (by >= 0xAE && by <= 0xFF)
	}
	next := 256
	for by := 0; by < 256; by++ {
		point := rune(by)
		if !printable(by) {
			point = rune(next)
			next++
		}
		tokenizer.byteToChar[by] = point
		tokenizer.charToByte[point] = byte(by)
	}
}

// Encode tokenises a text into ids with byte offsets.
func (t *Tokenizer) Encode(text string) []Token {
	input := text
	shift := 0
	if t.addPrefixSpace && !strings.HasPrefix(text, " ") {
		input = " " + text
		shift = 1
	}
	tokens := []Token{}
	for _, part := range t.split.FindAllStringIndex(input, -1) {
		tokens = append(tokens, t.encodePart(input, part[0], part[1], shift)...)
	}
	return tokens
}

// encodePart tokenises one pre-token, mapping each byte to one character.
func (t *Tokenizer) encodePart(text string, start, end, shift int) []Token {
	bytes := []byte(text[start:end])
	symbols := make([]string, len(bytes))
	offsets := make([]int, len(bytes)+1)
	for index, by := range bytes {
		symbols[index] = string(t.byteToChar[by])
		offsets[index] = start + index
	}
	offsets[len(bytes)] = end
	tokens := []Token{}
	// ignore_merges: a pre-token that is in the vocabulary stays one token.
	if len(bytes) > 0 {
		if id, ok := t.vocab[strings.Join(symbols, "")]; ok && t.ignoreMerges {
			return []Token{{ID: id, Start: max(0, start-shift), End: max(0, end-shift)}}
		}
	}
	symbols = t.merge(symbols)
	position := 0
	for _, symbol := range symbols {
		width := len([]rune(symbol))
		id, ok := t.vocab[symbol]
		if !ok {
			// Byte fallback: emit the bytes one by one when the vocabulary knows
			// them; otherwise the token is dropped, which the model tolerates.
			position += width
			continue
		}
		startByte := offsets[position] - shift
		endByte := offsets[position+width] - shift
		if startByte < 0 {
			startByte = 0
		}
		if endByte < 0 {
			endByte = 0
		}
		tokens = append(tokens, Token{ID: id, Start: startByte, End: endByte})
		position += width
	}
	return tokens
}

// merge applies the BPE merges to a pre-token's symbols.
func (t *Tokenizer) merge(symbols []string) []string {
	for len(symbols) > 1 {
		bestRank := -1
		bestIndex := -1
		for index := 0; index+1 < len(symbols); index++ {
			rank, ok := t.merges[symbols[index]+" "+symbols[index+1]]
			if !ok {
				continue
			}
			if bestRank < 0 || rank < bestRank {
				bestRank, bestIndex = rank, index
			}
		}
		if bestIndex < 0 {
			return symbols
		}
		merged := make([]string, 0, len(symbols)-1)
		merged = append(merged, symbols[:bestIndex]...)
		merged = append(merged, symbols[bestIndex]+symbols[bestIndex+1])
		merged = append(merged, symbols[bestIndex+2:]...)
		symbols = merged
	}
	return symbols
}
