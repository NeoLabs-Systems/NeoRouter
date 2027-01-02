package catalog

import (
	"sort"
	"strconv"
	"strings"
)

// A "latest" alias is a model id that names the rolling release of a family:
// "subq-savant-latest". CanonicalID strips the trailing "latest" token, so the
// alias shares its canonical id with the bare family name ("subqsavant"). When
// the metadata sources only list versioned ids ("subq-savant-1.5" ->
// "subqsavant15") the alias has no facts of its own and every derived field
// stays NULL, which makes gateways fall back to their own defaults. These
// helpers let such an alias inherit the newest versioned sibling's facts.

// latestAliasTokens splits a model id ending in "latest" into its family
// tokens: "subq-savant-latest" -> ["subq", "savant"]. ok is false for any
// other id.
func latestAliasTokens(modelID string) ([]string, bool) {
	tokens := modelTokens(modelID)
	if len(tokens) < 2 || tokens[len(tokens)-1] != "latest" {
		return nil, false
	}
	return tokens[:len(tokens)-1], true
}

// versionedSibling reports the version a sibling model id carries after the
// family tokens: ("subq-savant-1.5", ["subq", "savant"]) -> [1, 5]. ok is
// false when the id does not name a version of that family.
func versionedSibling(modelID string, family []string) ([]int, bool) {
	tokens := modelTokens(modelID)
	if len(tokens) <= len(family) {
		return nil, false
	}
	for i, want := range family {
		if tokens[i] != want {
			return nil, false
		}
	}
	version := []int{}
	for _, token := range tokens[len(family):] {
		for _, part := range strings.Split(token, ".") {
			if !isDigits(part, -1) {
				return nil, false
			}
			number, err := strconv.Atoi(part)
			if err != nil {
				return nil, false
			}
			version = append(version, number)
		}
	}
	return version, len(version) > 0
}

// modelTokens lower-cases a model id, drops a tier suffix and a vendor prefix
// and splits it on its separators.
func modelTokens(modelID string) []string {
	id := strings.ToLower(strings.TrimSpace(modelID))
	id = canonicalTierSuffix.ReplaceAllString(id, "")
	if at := strings.LastIndexByte(id, '/'); at >= 0 {
		id = id[at+1:]
	}
	return splitTokens(id)
}

// compareVersions orders two version tuples, zero-padding the shorter one:
// [1, 5] > [1, 4] and [1, 10] > [1, 9].
func compareVersions(left, right []int) int {
	length := len(left)
	if len(right) > length {
		length = len(right)
	}
	for i := 0; i < length; i++ {
		leftPart, rightPart := 0, 0
		if i < len(left) {
			leftPart = left[i]
		}
		if i < len(right) {
			rightPart = right[i]
		}
		if leftPart != rightPart {
			if leftPart < rightPart {
				return -1
			}
			return 1
		}
	}
	return 0
}

// latestAliasRecords returns the facts of the newest versioned sibling of a
// "latest" alias, or nil when no sample id is such an alias or no versioned
// sibling has facts. The versioned siblings share the alias's canonical id as
// a prefix and add only digits ("subqsavant" -> "subqsavant15"), so they are
// found without scanning every canonical.
func (v *metadataView) latestAliasRecords(canonical string, sampleModelIDs []string) []*Fact {
	for _, sample := range sampleModelIDs {
		family, ok := latestAliasTokens(sample)
		if !ok {
			continue
		}
		candidates := make([]string, 0, 8)
		for key := range v.idx.byCanonical {
			if len(key) > len(canonical) && strings.HasPrefix(key, canonical) && isDigits(key[len(canonical):], -1) {
				candidates = append(candidates, key)
			}
		}
		sort.Strings(candidates)
		var best []*Fact
		bestVersion := []int{}
		bestRelease := ""
		for _, key := range candidates {
			records := v.idx.byCanonical[key]
			for _, record := range records {
				id := record.ModelID
				if id == "" {
					id = record.ID
				}
				version, ok := versionedSibling(id, family)
				if !ok {
					continue
				}
				order := compareVersions(version, bestVersion)
				if best == nil || order > 0 || order == 0 && record.ReleaseDate > bestRelease {
					best = records
					bestVersion = version
					bestRelease = record.ReleaseDate
				}
			}
		}
		if best != nil {
			return best
		}
	}
	return nil
}
