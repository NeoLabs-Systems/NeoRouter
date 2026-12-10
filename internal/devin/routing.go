package devin

import (
	"sort"
	"strings"
)

// Reasoning-level handling for Devin model configs.
//
// Devin advertises one wire config per (model, reasoning level), either as
// "<model>-<level>" (e.g. "swe-2-max") or as members of a server-declared
// family lane. Listing every variant as its own model would flood the catalogue
// with duplicates that no metadata source can match, so discovery collapses the
// variants into one model per family, and a request's reasoning_effort is
// routed back to the wire uid of that level (CollapsedModel.Wire).

// canonicalLevelRank orders observed levels low→high for stable storage.
var canonicalLevelRank = map[string]int{
	"extra-low": 0,
	"minimal":   1,
	"low":       2,
	"medium":    3,
	"high":      4,
	"xhigh":     5,
	"max":       6,
}

func normalizeLevelToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	switch s {
	case "x-high", "xhigh":
		return "xhigh"
	case "extra-low", "extralow", "extra_low":
		return "extra-low"
	}
	return s
}

func isLevelToken(s string) bool {
	_, ok := canonicalLevelRank[normalizeLevelToken(s)]
	return ok
}

// SplitReasoningSuffix splits a "<model>-<level>" wire id into its base and
// canonical level. It reports ok=false for bare ids and for trailing
// segments outside the reasoning vocabulary ("swe-1-7" keeps its "7").
func SplitReasoningSuffix(id string) (base, level string, ok bool) {
	t := strings.TrimSpace(id)
	if t == "" {
		return "", "", false
	}
	if tail := "-extra-low"; len(t) > len(tail) && strings.EqualFold(t[len(t)-len(tail):], tail) {
		if base := strings.TrimSpace(t[:len(t)-len(tail)]); base != "" {
			return base, "extra-low", true
		}
	}
	if tail := "-x-high"; len(t) > len(tail) && strings.EqualFold(t[len(t)-len(tail):], tail) {
		if base := strings.TrimSpace(t[:len(t)-len(tail)]); base != "" {
			return base, "xhigh", true
		}
	}
	i := strings.LastIndex(t, "-")
	if i <= 0 || i+1 >= len(t) {
		return t, "", false
	}
	if tok := normalizeLevelToken(t[i+1:]); isLevelToken(tok) {
		if base := strings.TrimSpace(t[:i]); base != "" {
			return base, tok, true
		}
	}
	return t, "", false
}

// Wire is the uid a request for this model is sent as: the uid of the
// requested reasoning level when the model routes one, the "off" route for an
// explicit off, and the model's default uid otherwise.
func (m CollapsedModel) Wire(effort string) string {
	switch e := strings.ToLower(strings.TrimSpace(effort)); e {
	case "":
	case "off", "none", "disabled":
		if uid := strings.TrimSpace(m.Routing["off"]); uid != "" {
			return uid
		}
	default:
		if uid := strings.TrimSpace(m.Routing[normalizeLevelToken(e)]); uid != "" {
			return uid
		}
	}
	if m.DefaultUID != "" {
		return m.DefaultUID
	}
	return m.ID
}

// CollapsedModel is one base model with the union of its observed reasoning
// levels, ready for a single enriched provider_models row.
type CollapsedModel struct {
	ID            string
	Name          string
	ContextWindow int
	MaxTokens     int
	ImageInput    bool
	Reasoning     bool
	// Levels are the reasoning levels the model routes, low to high.
	Levels []string
	// Routing maps a reasoning level (and "off") to the wire uid that serves
	// it: declared by the server for family lanes, observed as
	// "<base>-<level>" variants otherwise. Empty when nothing routes.
	Routing map[string]string
	// DefaultUID is the wire uid a request without a reasoning level is sent
	// as. A collapsed id (a family lane, or a base seen only with suffixes) is
	// not itself a wire uid, so this is what makes every listed id chattable.
	DefaultUID string
	// Costs are the highest per-million-token rates of any member, so a model
	// is only free when every level of it is. CostKnown is false when any
	// member stated no price.
	InputCost, OutputCost, CacheReadCost float64
	CostKnown                            bool
	ToolCalls                            bool
}

// familyEffortValue maps a normalized family effort name to its canonical
// level ("off" for disabled tiers).
func familyEffortValue(norm string) (string, bool) {
	switch norm {
	case "none", "nothinking":
		return "off", true
	case "minimal", "low", "medium", "high", "xhigh", "max":
		return norm, true
	}
	return "", false
}

// normalizeFamilyKey collapses punctuation to single spaces ("Reasoning
// Effort" -> "reasoning effort").
func normalizeFamilyKey(s string) string {
	var b strings.Builder
	space := true
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// normalizeEffortName drops punctuation entirely ("X High" -> "xhigh").
func normalizeEffortName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeLaneID maps a family label to a gateway id ("GPT-5.6 Sol" ->
// "gpt-5-6-sol").
func normalizeLaneID(label string) string {
	var b strings.Builder
	dash := true
	for _, r := range strings.ToLower(label) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(strings.TrimSpace(b.String()), "-")
}

// laneAccum builds one server-declared family lane.
type laneAccum struct {
	id, name string
	members  []DiscoveredModel
	uids     []string
	routing  map[string]string
	defUID   string
	hasDef   bool
}

// collectLane files a config under its family lane. It reports whether the
// config was consumed (false when it carries no usable family lane).
func collectLane(lanes map[string]*laneAccum, order *[]string, m DiscoveredModel, uid string) bool {
	if m.Family == nil {
		return false
	}
	label := strings.TrimSpace(m.Family.Label)
	if label == "" {
		return false
	}
	var effort string
	var hasEffort bool
	var thinking *bool
	fast, oneM := false, false
	for _, e := range m.Family.Entries {
		if e.Key == "" {
			continue
		}
		key := normalizeFamilyKey(e.Key)
		switch {
		case key == "fast mode":
			fast = e.Order == 1
		case key == "thinking":
			t := e.Order == 1
			thinking = &t
		case key == "1m context":
			oneM = e.Order == 1
		case key == "effort" || key == "reasoning effort":
			if lv, ok := familyEffortValue(normalizeEffortName(e.Name)); ok {
				effort, hasEffort = lv, true
			}
		}
	}
	// Paired non-thinking configs share the thinking twin's effort label;
	// the explicit Thinking axis decides whether the route is off.
	if thinking != nil && !*thinking {
		effort, hasEffort = "off", true
	}
	baseID := normalizeLaneID(label)
	if baseID == "" {
		return false
	}
	laneID := baseID
	laneName := label
	if oneM {
		laneID += "-1m"
		laneName += " 1M"
	}
	if fast {
		laneID += "-fast"
		laneName += " Fast"
	}
	lane, ok := lanes[laneID]
	if !ok {
		lane = &laneAccum{id: laneID, name: laneName, routing: map[string]string{}}
		lanes[laneID] = lane
		*order = append(*order, laneID)
	}
	lane.members = append(lane.members, m)
	lane.uids = append(lane.uids, uid)
	if !lane.hasDef && (m.DefaultInFamily || m.Family.IsDefault) {
		lane.defUID, lane.hasDef = uid, true
	}
	if hasEffort {
		if _, claimed := lane.routing[effort]; !claimed {
			lane.routing[effort] = uid
		}
	}
	return true
}

// laneLevels returns the lane's routable effort levels in canonical order
// (excluding the "off" route, which is not a reasoning level).
func laneLevels(routing map[string]string) []string {
	var out []string
	for lv := range routing {
		if lv == "off" {
			continue
		}
		out = append(out, lv)
	}
	sort.Slice(out, func(i, j int) bool { return canonicalLevelRank[out[i]] < canonicalLevelRank[out[j]] })
	return out
}

func fallbackName(base string) string {
	for _, m := range PublicModels {
		if m.ID == base {
			return m.Name
		}
	}
	return ""
}

// costs folds members' prices into one model's: the highest rate of any
// member, known only when every member stated one.
type costs struct {
	in, out, read float64
	known         bool
	seen          bool
}

func (c *costs) add(m DiscoveredModel) {
	if !c.seen {
		c.known, c.seen = true, true
	}
	c.known = c.known && m.CostKnown
	c.in = max(c.in, m.InputCost)
	c.out = max(c.out, m.OutputCost)
	c.read = max(c.read, m.CacheReadCost)
}

func (c costs) apply(model *CollapsedModel) {
	model.InputCost, model.OutputCost, model.CacheReadCost = c.in, c.out, c.read
	model.CostKnown = c.known
}

// CollapseModels groups raw discovered configs into one model per family.
// Configs with a server-declared family lane collapse by lane (the server's
// effort→uid routing); the rest collapse by "<base>-<level>" suffix, with the
// routing built from the observed variants. Display names prefer the live bare
// member, then the seed catalogue, then the upper-cased base.
func CollapseModels(raw []DiscoveredModel) []CollapsedModel {
	lanes := map[string]*laneAccum{}
	var laneOrder []string
	var standalone []DiscoveredModel
	for _, m := range raw {
		if !collectLane(lanes, &laneOrder, m, m.ID) {
			standalone = append(standalone, m)
		}
	}
	laneByID := map[string]*laneAccum{}
	for _, id := range laneOrder {
		lane := lanes[id]
		// A lane with no reasoning route has nothing to route: its members are
		// listed on their own.
		if len(laneLevels(lane.routing)) == 0 {
			standalone = append(standalone, lane.members...)
			continue
		}
		laneByID[id] = lane
	}
	type accum struct {
		rep      DiscoveredModel
		hasRep   bool
		bare     bool
		bareName string
		ctx, max int
		image    bool
		reason   bool
		tools    bool
		levels   map[string]bool
		cost     costs
	}
	groups := map[string]*accum{}
	for _, m := range standalone {
		base, lvl, suffixed := SplitReasoningSuffix(m.ID)
		key := m.ID
		if suffixed {
			key = base
		}
		// A suffixed config whose base is a family lane fills a level the lane
		// does not route yet.
		if lane, ok := laneByID[key]; ok {
			if suffixed {
				if _, claimed := lane.routing[lvl]; !claimed {
					lane.routing[lvl] = m.ID
				}
			}
			lane.members = append(lane.members, m)
			continue
		}
		a, ok := groups[key]
		if !ok {
			a = &accum{levels: map[string]bool{}}
			groups[key] = a
		}
		if !suffixed {
			a.rep, a.hasRep, a.bare, a.bareName = m, true, true, m.Name
		} else if !a.hasRep {
			a.rep, a.hasRep = m, true
		}
		a.ctx = max(a.ctx, m.ContextWindow)
		a.max = max(a.max, m.MaxTokens)
		a.image = a.image || m.ImageInput
		a.reason = a.reason || m.Reasoning
		a.tools = a.tools || m.ToolCalls
		a.cost.add(m)
		if suffixed {
			a.levels[lvl] = true
		}
	}
	out := make([]CollapsedModel, 0, len(laneByID)+len(groups))
	for _, id := range laneOrder {
		if lane, ok := laneByID[id]; ok {
			out = append(out, laneModel(lane))
		}
	}
	for base, a := range groups {
		name := a.bareName
		if name == "" {
			name = fallbackName(base)
		}
		if name == "" && a.hasRep {
			name = a.rep.Name
		}
		if name == "" {
			name = strings.ToUpper(base)
		}
		var levels []string
		for lv := range a.levels {
			levels = append(levels, lv)
		}
		sort.Slice(levels, func(i, j int) bool {
			return canonicalLevelRank[levels[i]] < canonicalLevelRank[levels[j]]
		})
		ctx, maxOut := a.ctx, a.max
		if ctx <= 0 {
			ctx = defaultContextWindow
		}
		if maxOut <= 0 {
			maxOut = defaultMaxTokens
		}
		// The base is a wire uid only when a bare config exists; a base seen
		// only with suffixes is sent as the first variant observed.
		defaultUID := base
		if !a.bare {
			defaultUID = a.rep.ID
		}
		model := CollapsedModel{
			ID: base, Name: name,
			ContextWindow: ctx, MaxTokens: maxOut,
			ImageInput: a.image, Reasoning: a.reason,
			Levels: levels, Routing: suffixRouting(base, levels),
			DefaultUID: defaultUID,
			ToolCalls:  a.tools,
		}
		a.cost.apply(&model)
		out = append(out, model)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// suffixRouting builds an explicit effort→uid map for observed
// "<base>-<level>" variants.
func suffixRouting(base string, levels []string) map[string]string {
	routing := make(map[string]string, len(levels))
	for _, lv := range levels {
		routing[lv] = base + "-" + lv
	}
	return routing
}

// laneModel renders one family lane as a collapsed model. Scalars come from the
// server's default member (else the first member); the context window takes
// the lane maximum. A request without a reasoning level is sent as the default
// member.
func laneModel(lane *laneAccum) CollapsedModel {
	rep := lane.members[0]
	if lane.hasDef {
		for _, m := range lane.members {
			if m.ID == lane.defUID {
				rep = m
				break
			}
		}
	}
	ctx := rep.ContextWindow
	image, reason, tools := false, false, false
	var cost costs
	for _, m := range lane.members {
		ctx = max(ctx, m.ContextWindow)
		image = image || m.ImageInput
		reason = reason || m.Reasoning
		tools = tools || m.ToolCalls
		cost.add(m)
	}
	if ctx <= 0 {
		ctx = defaultContextWindow
	}
	maxOut := rep.MaxTokens
	if maxOut <= 0 {
		maxOut = defaultMaxTokens
	}
	routing := make(map[string]string, len(lane.routing))
	for k, v := range lane.routing {
		routing[k] = v
	}
	model := CollapsedModel{
		ID: lane.id, Name: lane.name,
		ContextWindow: ctx, MaxTokens: maxOut,
		ImageInput: image, Reasoning: reason,
		Levels: laneLevels(lane.routing), Routing: routing,
		DefaultUID: rep.ID,
		ToolCalls:  tools,
	}
	cost.apply(&model)
	return model
}
