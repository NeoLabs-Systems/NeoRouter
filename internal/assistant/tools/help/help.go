// Package help is the assistant's product knowledge: a curated, embedded
// knowledge base about NeoRouter and the always-on search_help tool over it.
//
// knowledge.md holds one answer per "## " section. Search is plain keyword
// scoring (title words count more, rare words more than common ones), which is
// predictable, needs no model and works for small models that only have to
// pass a few words.
package help

import (
	"context"
	_ "embed"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

//go:embed knowledge.md
var knowledge string

// Section is one answer of the knowledge base.
type Section struct {
	Title string `json:"title"`
	Text  string `json:"text"`

	title map[string]bool
	terms map[string]int
}

// index is the parsed knowledge base with document frequencies.
type index struct {
	sections []*Section
	df       map[string]int
}

var base = build(knowledge)

// maxResults is how many sections one search returns at most.
const maxResults = 3

// Register adds search_help, offered in every conversation.
func Register(r *agent.Registry) {
	r.Add(agent.Tool{
		Name:  "search_help",
		Label: "Looking it up",
		Description: "Search NeoRouter's help for how features work, what settings mean and how to set up apps " +
			"(base URL, keys, model names, routing, privacy, pools, teams, mail). Use a few keywords.",
		Params: kit.Params(map[string]any{"query": kit.String("A few keywords, e.g. 'cursor setup' or 'budget per key'.")}, "query"),
		Run: func(_ context.Context, args map[string]any) (agent.Result, error) {
			found := Search(kit.Str(args, "query"), maxResults)
			if len(found) == 0 {
				return agent.Result{
					Data:    map[string]any{"results": []any{}, "topics": Titles()},
					Summary: "Nothing found",
				}, nil
			}
			results := make([]map[string]string, len(found))
			for i, section := range found {
				results[i] = map[string]string{"title": section.Title, "text": section.Text}
			}
			return agent.Result{Data: map[string]any{"results": results}, Summary: found[0].Title}, nil
		},
	})
}

// Titles lists every section title.
func Titles() []string {
	out := make([]string, len(base.sections))
	for i, section := range base.sections {
		out[i] = section.Title
	}
	return out
}

// Search returns up to limit sections for query, best first. Sections far
// below the best one are left out.
func Search(query string, limit int) []*Section {
	words := expand(tokens(query))
	if len(words) == 0 {
		return nil
	}
	type hit struct {
		section *Section
		score   float64
	}
	var hits []hit
	n := float64(len(base.sections))
	for _, section := range base.sections {
		score := 0.0
		for word := range words {
			df := base.df[word]
			if df == 0 {
				continue
			}
			idf := math.Log(1 + n/float64(df))
			weight := math.Min(float64(section.terms[word]), 3)
			if section.title[word] {
				weight += 4
			}
			score += idf * weight
		}
		if score > 0 {
			hits = append(hits, hit{section, score})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
	var out []*Section
	for _, h := range hits {
		if len(out) == limit || h.score < hits[0].score*0.4 {
			break
		}
		out = append(out, h.section)
	}
	return out
}

func build(source string) *index {
	idx := &index{df: map[string]int{}}
	for _, part := range strings.Split(source, "\n## ")[1:] {
		title, body, _ := strings.Cut(part, "\n")
		section := &Section{Title: strings.TrimSpace(title), Text: strings.TrimSpace(body), title: map[string]bool{}, terms: map[string]int{}}
		for _, word := range tokens(section.Title) {
			section.title[word] = true
			section.terms[word]++
		}
		for _, word := range tokens(section.Text) {
			section.terms[word]++
		}
		for word := range section.terms {
			idx.df[word]++
		}
		idx.sections = append(idx.sections, section)
	}
	return idx
}

// tokens splits text into stemmed lower-case words without stop words. A
// compound such as "auto:smart" or "x-neorouter-model" also yields its parts.
func tokens(text string) []string {
	var out []string
	for _, field := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ':' && r != '-' && r != '_' && r != '/'
	}) {
		field = strings.Trim(field, ":-_/")
		if field == "" {
			continue
		}
		parts := strings.FieldsFunc(field, func(r rune) bool { return r == ':' || r == '-' || r == '_' || r == '/' })
		if len(parts) > 1 {
			out = append(out, field)
		}
		for _, part := range parts {
			if !stop[part] {
				out = append(out, stem(part))
			}
		}
	}
	return out
}

// stem drops common English endings, so "keys" finds "key".
func stem(word string) string {
	if len(word) <= 3 {
		return word
	}
	for _, suffix := range []string{"ing", "ies", "es", "s", "ed"} {
		if strings.HasSuffix(word, suffix) && len(word)-len(suffix) >= 3 {
			base := strings.TrimSuffix(word, suffix)
			if suffix == "ies" {
				return base + "y"
			}
			if suffix == "es" && !strings.HasSuffix(base, "s") && !strings.HasSuffix(base, "x") && !strings.HasSuffix(base, "ch") && !strings.HasSuffix(base, "sh") {
				return base + "e"
			}
			return base
		}
	}
	return word
}

// expand adds the English words for German and colloquial ones.
func expand(words []string) map[string]bool {
	out := map[string]bool{}
	for _, word := range words {
		out[word] = true
		for _, synonym := range synonyms[word] {
			for _, token := range tokens(synonym) {
				out[token] = true
			}
		}
	}
	return out
}

// stop are words that say nothing about the topic.
var stop = func() map[string]bool {
	out := map[string]bool{}
	for _, word := range strings.Fields(`a an and are as at be by can do does for from how i in is it its me my of on or
		set setup the this to use using what when where which who why will with you your
		der die das ein eine und ist wie was wo mit für von zu auf ich mein meine sie ihr ihre
		kann können nutzen benutzen einrichten`) {
		out[word] = true
	}
	return out
}()

// synonyms map words people type (German, everyday English) to the words the
// knowledge base uses.
var synonyms = stemKeys(map[string][]string{
	"datenschutz":   {"privacy shield personal data"},
	"privatsphäre":  {"privacy"},
	"anonym":        {"privacy hide"},
	"verbergen":     {"hide privacy"},
	"schlüssel":     {"key"},
	"apikey":        {"key"},
	"token":         {"key token"},
	"kosten":        {"cost budget paid"},
	"cost":          {"budget paid"},
	"spend":         {"budget spending"},
	"ausgaben":      {"budget spending"},
	"limit":         {"limit budget rate"},
	"grenze":        {"limit"},
	"gratis":        {"free"},
	"kostenlos":     {"free"},
	"kostenlose":    {"free"},
	"kostenlosen":   {"free"},
	"freie":         {"free"},
	"umsonst":       {"free"},
	"cheap":         {"free cost"},
	"günstig":       {"free cost"},
	"anbieter":      {"provider"},
	"verbindung":    {"connection provider"},
	"modell":        {"model"},
	"modelle":       {"model"},
	"gruppe":        {"group routing"},
	"routinggruppe": {"routing group"},
	"stil":          {"style routing"},
	"schnell":       {"fast"},
	"schnellste":    {"fast"},
	"klug":          {"smart"},
	"intelligent":   {"smart intelligence"},
	"best":          {"smart"},
	"komprimierung": {"compression"},
	"komprimieren":  {"compression"},
	"compress":      {"compression"},
	"kleiner":       {"compression"},
	"team":          {"team member"},
	"mitglied":      {"team member"},
	"einladen":      {"invite team pool"},
	"einladung":     {"invite"},
	"teilen":        {"pool share"},
	"share":         {"pool"},
	"freunde":       {"pool"},
	"friend":        {"pool"},
	"erweiterung":   {"extensions"},
	"erweiterungen": {"extensions"},
	"plugin":        {"extensions"},
	"plugins":       {"extensions"},
	"integration":   {"extensions"},
	"addon":         {"extensions"},
	"mail":          {"email mailbox"},
	"e-mail":        {"email mailbox"},
	"postfach":      {"mailbox email"},
	"profil":        {"account profile"},
	"konto":         {"account"},
	"passwort":      {"password"},
	"anmelden":      {"sign"},
	"login":         {"sign"},
	"abo":           {"plan subscription"},
	"abonnement":    {"plan subscription"},
	"chatgpt":       {"plan subscription chatgpt"},
	"lokal":         {"local"},
	"ollama":        {"local ollama"},
	"fehler":        {"error"},
	"kaputt":        {"error problem"},
	"broken":        {"error problem"},
	"fail":          {"fallback error"},
	"langsam":       {"fast speed"},
	"slow":          {"fast speed"},
	"statistik":     {"analytics activity"},
	"statistic":     {"analytics activity"},
	"stats":         {"analytics activity"},
	"verlauf":       {"activity"},
	"history":       {"activity"},
	"aktualisieren": {"update"},
	"upgrade":       {"update"},
	"installieren":  {"install"},
	"url":           {"base url address"},
	"adresse":       {"address base url"},
	"endpoint":      {"base url"},
	"endpunkt":      {"base url"},
	"vscode":        {"cline continue"},
	"claude":        {"claude anthropic"},
	"openai":        {"openai sdk"},
	"python":        {"openai sdk python"},
	"javascript":    {"openai sdk javascript"},
	"rechte":        {"permission team"},
	"berechtigung":  {"permission"},
	"ablauf":        {"expiry"},
	"expire":        {"expiry"},
	"widerrufen":    {"revoke"},
	"löschen":       {"delete"},
	"sparen":        {"saving"},
	"save":          {"saving"},
	"websuche":      {"web search"},
	"suche":         {"search"},
	"priorität":     {"priority"},
	"rate":          {"rate limit"},
	"parallel":      {"parallel concurrency"},
	"gleichzeitig":  {"parallel concurrency"},
	"fallback":      {"fallback"},
	"ausfall":       {"fallback"},
	"rpm":           {"rate limit request minute"},
	"zdr":           {"privacy score retention"},
	"training":      {"privacy score train"},
})

// stemKeys stems the keys, since queries are stemmed before the lookup.
func stemKeys(in map[string][]string) map[string][]string {
	out := make(map[string][]string, len(in))
	for word, list := range in {
		key := stem(word)
		out[key] = append(out[key], list...)
	}
	return out
}
