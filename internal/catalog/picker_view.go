package catalog

// The model picker's short list: already-authorized entries projected for
// display. Nothing here is an availability or routing decision.

import "sort"

// PickerSetting is the user setting that holds the picker preferences.
const PickerSetting = "model_picker_v1"

// PickerPrefs is what a person chose to see in the picker.
type PickerPrefs struct {
	ShowAll bool     `json:"showAll"`
	Pinned  []string `json:"pinned"`
}

// PickerCandidate is what the picker needs to know about one reachable model.
type PickerCandidate struct {
	ID, Canonical, AccountID    string
	Available, Peer, Free, Plan bool
}

// Prefer a currently available, locally configured, lower-cost representative.
// This is a stable display tie-breaker, not a promise about execution order.
func betterPick(a, b PickerCandidate) bool {
	if a.Available != b.Available {
		return a.Available
	}
	if a.Peer != b.Peer {
		return !a.Peer
	}
	if a.Free != b.Free {
		return a.Free
	}
	if a.Plan != b.Plan {
		return a.Plan
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return a.AccountID < b.AccountID
}

// PickModels returns one exact, reachable ID per canonical model. The short view
// shows explicitly pinned models plus up to six available non-peer defaults.
// Auto aliases and routing groups are listed separately by their callers.
func PickModels[T any](rows []T, prefs PickerPrefs, candidate func(T) PickerCandidate) []T {
	type choice struct {
		row  T
		item PickerCandidate
		key  string
	}
	best := make(map[string]choice)
	pins := make(map[string]bool, len(prefs.Pinned))
	for _, id := range prefs.Pinned {
		pins[id] = true
	}
	for _, row := range rows {
		c := candidate(row)
		key := c.Canonical
		if key == "" {
			key = c.ID
		}
		if key == "" {
			continue
		}
		if !prefs.ShowAll && !pins[key] && (c.Peer || !c.Available) {
			continue
		}
		if prev, ok := best[key]; !ok || betterPick(c, prev.item) {
			best[key] = choice{row, c, key}
		}
	}
	ordered := make([]choice, 0, len(best))
	for _, item := range best {
		ordered = append(ordered, item)
	}
	sort.Slice(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if pins[a.key] != pins[b.key] {
			return pins[a.key]
		}
		if a.item.ID == b.item.ID {
			return a.key < b.key
		}
		return betterPick(a.item, b.item)
	})
	out := make([]T, 0, len(ordered))
	defaults := 0
	for _, c := range ordered {
		if !pins[c.key] && !prefs.ShowAll {
			if defaults >= 6 {
				break
			}
			defaults++
		}
		out = append(out, c.row)
	}
	return out
}
