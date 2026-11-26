// aislop-ignore-file ai-slop/hardcoded-id -- enrichment struct fields describe content metadata, not deployment identifiers
package concepts

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Load reads a JSON concept file, validates the graph, topo-sorts, and returns a DAG.
func Load(path string) (*DAG, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read concepts file: %w", err)
	}
	var raw []Concept
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse concepts: %w", err)
	}
	return Build(raw)
}

// LoadDir reads all .json files from a directory, merges, validates, topo-sorts, and returns a DAG.
// enrichment.json is merged as heuristics (Variants/Encompasses/InterferenceGroup/KeyPrerequisites) on top of base concepts.
func LoadDir(dir string) (*DAG, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read concepts dir: %w", err)
	}
	var raw []Concept
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if e.Name() == "enrichment.json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		var batch []Concept
		if err := json.Unmarshal(data, &batch); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		raw = append(raw, batch...)
	}
	// Merge enrichment heuristics (Variants, Encompasses, InterferenceGroup, KeyPrerequisites, Prerequisites)
	if err := mergeEnrichment(dir, raw); err != nil {
		return nil, err
	}
	// Ingest knowledge points from data/lessons/kp/<concept_id>.json
	if err := mergeKnowledgePoints(dir, raw); err != nil {
		return nil, err
	}
	// Density is enforced in one place only, by validate(). A second copy here
	// measured in-degree as len(Prerequisites) while validate() measures
	// len(Prerequisites)+len(Encompasses), so two gates could disagree about the
	// same corpus and report different floors for it.
	return Build(raw)
}

// enrichmentEntry mirrors the loose schema in data/concepts/enrichment.json.
type enrichmentEntry struct {
	ID                string           `json:"id"`
	Heuristic         string           `json:"heuristic"`
	Note              string           `json:"note"`
	Prerequisites     []string         `json:"prerequisites"`
	Encompasses       []string         `json:"encompasses"`
	KeyPrerequisites  []string         `json:"key_prerequisites"`
	InterferenceGroup string           `json:"interference_group"`
	Members           []string         `json:"members"`
	Variants          []Variant        `json:"variants"`
	KnowledgePoints   []KnowledgePoint `json:"knowledge_points"`
}

func mergeEnrichment(dir string, raw []Concept) error {
	path := filepath.Join(dir, "enrichment.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read enrichment.json: %w", err)
	}
	var entries []enrichmentEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("parse enrichment.json: %w", err)
	}
	// Index concepts by ID for patching
	idx := make(map[string]*Concept, len(raw))
	for i := range raw {
		idx[raw[i].ID] = &raw[i]
	}
	for _, e := range entries {
		if e.ID != "" {
			c, ok := idx[e.ID]
			if !ok {
				return fmt.Errorf("enrichment id %q not found in DAG", e.ID)
			}
			if len(e.Prerequisites) > 0 {
				c.Prerequisites = appendUnique(c.Prerequisites, e.Prerequisites)
			}
			if len(e.Encompasses) > 0 {
				c.Encompasses = appendUnique(c.Encompasses, e.Encompasses)
			}
			if len(e.KeyPrerequisites) > 0 {
				c.KeyPrerequisites = appendUnique(c.KeyPrerequisites, e.KeyPrerequisites)
			}
			if e.InterferenceGroup != "" {
				if c.InterferenceGroup != "" && c.InterferenceGroup != e.InterferenceGroup {
					return fmt.Errorf("concept %q interference_group conflict: %q vs %q", e.ID, c.InterferenceGroup, e.InterferenceGroup)
				}
				c.InterferenceGroup = e.InterferenceGroup
			}
			if len(e.Variants) > 0 {
				c.Variants = append(c.Variants, e.Variants...)
			}
			if len(e.KnowledgePoints) > 0 {
				c.KnowledgePoints = append(c.KnowledgePoints, e.KnowledgePoints...)
			}
		} else if e.InterferenceGroup != "" && len(e.Members) > 0 {
			for _, mid := range e.Members {
				c, ok := idx[mid]
				if !ok {
					return fmt.Errorf("enrichment member %q (group %q) not found", mid, e.InterferenceGroup)
				}
				if c.InterferenceGroup != "" && c.InterferenceGroup != e.InterferenceGroup {
					return fmt.Errorf("concept %q interference_group conflict: %q vs %q", mid, c.InterferenceGroup, e.InterferenceGroup)
				}
				c.InterferenceGroup = e.InterferenceGroup
			}
		}
	}
	return nil
}

func appendUnique(slice []string, items []string) []string {
	seen := make(map[string]bool, len(slice))
	for _, s := range slice {
		seen[s] = true
	}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			slice = append(slice, item)
		}
	}
	return slice
}

type kpShardItem struct {
	Label    string   `json:"label"`
	Section  string   `json:"section"`
	Subgoals []string `json:"subgoals"`
}

func findKPDir(dir string) string {
	candidate := filepath.Join(filepath.Dir(dir), "lessons", "kp")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	for _, fallback := range []string{
		"data/lessons/kp",
		"../data/lessons/kp",
		"../../data/lessons/kp",
		"../../../data/lessons/kp",
	} {
		if info, err := os.Stat(fallback); err == nil && info.IsDir() {
			return fallback
		}
	}
	return ""
}

func mergeKnowledgePoints(dir string, raw []Concept) error {
	kpDir := findKPDir(dir)
	if kpDir == "" {
		return nil
	}
	for i := range raw {
		c := &raw[i]
		if len(c.KnowledgePoints) > 0 {
			continue
		}
		path := filepath.Join(kpDir, c.ID+".json")
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("read kp shard %s: %w", path, err)
		}
		var items []kpShardItem
		if err := json.Unmarshal(data, &items); err != nil {
			return fmt.Errorf("parse kp shard %s: %w", path, err)
		}
		kps := make([]KnowledgePoint, 0, len(items))
		for idx, item := range items {
			title := item.Label
			if title == "" {
				title = item.Section
			}
			kps = append(kps, KnowledgePoint{
				Ordinal:  idx + 1,
				Title:    title,
				Section:  item.Section,
				Subgoals: item.Subgoals,
			})
		}
		c.KnowledgePoints = kps
	}
	return nil
}

// Build validates a concept slice (no cycles, orphan prereqs, empty/duplicate IDs), topo-sorts, and returns a DAG.
func Build(raw []Concept) (*DAG, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("concepts slice is empty")
	}
	if err := validate(raw); err != nil {
		return nil, err
	}
	return build(raw), nil
}

func build(raw []Concept) *DAG {
	cmap := make(map[string]*Concept, len(raw))
	for i := range raw {
		c := raw[i]
		cmap[c.ID] = &c
	}

	// Compute prereqsOf and dependentsOf
	prereqMap := make(map[string][]*Concept, len(raw))
	depMap := make(map[string][]*Concept, len(raw))
	for _, c := range raw {
		for _, pid := range c.Prerequisites {
			if p, ok := cmap[pid]; ok {
				prereqMap[c.ID] = append(prereqMap[c.ID], p)
				depMap[pid] = append(depMap[pid], cmap[c.ID])
			}
		}
	}

	// Compute encompassesOf and encompassedBy
	encompassedBy := make(map[string][]*Concept, len(raw))
	encompassesOf := make(map[string][]*Concept, len(raw))
	for _, c := range raw {
		for _, eid := range c.Encompasses {
			if target, ok := cmap[eid]; ok {
				encompassesOf[c.ID] = append(encompassesOf[c.ID], target)
				encompassedBy[eid] = append(encompassedBy[eid], cmap[c.ID])
			}
		}
	}

	// Compute interferersOf by InterferenceGroup
	groupMembers := make(map[string][]*Concept)
	for _, c := range raw {
		if c.InterferenceGroup != "" {
			groupMembers[c.InterferenceGroup] = append(groupMembers[c.InterferenceGroup], cmap[c.ID])
		}
	}
	interferersOf := make(map[string][]*Concept, len(raw))
	for _, members := range groupMembers {
		for _, c := range members {
			for _, other := range members {
				if other.ID != c.ID {
					interferersOf[c.ID] = append(interferersOf[c.ID], other)
				}
			}
		}
	}

	// Topological sort via Kahn's algorithm, includes prerequisites + encompasses as edges
	inDegree := make(map[string]int, len(raw))
	for _, c := range raw {
		inDegree[c.ID] = len(c.Prerequisites) + len(c.Encompasses)
	}
	var queue []string
	for _, c := range raw {
		if inDegree[c.ID] == 0 {
			queue = append(queue, c.ID)
		}
	}
	// depMap for Kahn includes both prerequisites and encompasses dependents
	combinedDepMap := make(map[string][]*Concept, len(raw))
	for k, v := range depMap {
		combinedDepMap[k] = append([]*Concept(nil), v...)
	}
	for eid, encompassors := range encompassedBy {
		for _, enc := range encompassors {
			combinedDepMap[eid] = append(combinedDepMap[eid], enc)
		}
	}
	var order []*Concept
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, cmap[id])
		for _, dep := range combinedDepMap[id] {
			inDegree[dep.ID]--
			if inDegree[dep.ID] == 0 {
				queue = append(queue, dep.ID)
			}
		}
	}

	// Collect unique domains, preserving order of first appearance
	seen := make(map[string]bool)
	var domains []string
	for _, c := range order {
		if !seen[c.Domain] {
			seen[c.Domain] = true
			domains = append(domains, c.Domain)
		}
	}
	sort.Strings(domains)

	return &DAG{
		concepts:      cmap,
		order:         order,
		domains:       domains,
		prereqsOf:     prereqMap,
		dependentsOf:  depMap,
		encompassedBy: encompassedBy,
		encompassesOf: encompassesOf,
		interferersOf: interferersOf,
	}
}

func validate(raw []Concept) error {
	ids := make(map[string]bool, len(raw))
	for _, c := range raw {
		if c.ID == "" {
			return fmt.Errorf("concept with empty ID")
		}
		if ids[c.ID] {
			return fmt.Errorf("duplicate concept ID %q", c.ID)
		}
		ids[c.ID] = true
	}

	// Detect orphan prerequisites
	for _, c := range raw {
		for _, pid := range c.Prerequisites {
			if !ids[pid] {
				return fmt.Errorf("concept %q requires %q which does not exist", c.ID, pid)
			}
		}
		for _, eid := range c.Encompasses {
			if !ids[eid] {
				return fmt.Errorf("concept %q encompasses %q which does not exist", c.ID, eid)
			}
			if eid == c.ID {
				return fmt.Errorf("concept %q cannot encompass itself", c.ID)
			}
		}
		for _, kpid := range c.KeyPrerequisites {
			if !ids[kpid] {
				return fmt.Errorf("concept %q key_prerequisite %q does not exist", c.ID, kpid)
			}
		}
		for _, kpid := range c.KeyPrerequisites {
			found := false
			for _, pid := range c.Prerequisites {
				if pid == kpid {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("concept %q key_prerequisite %q must be a prerequisite", c.ID, kpid)
			}
		}
		for _, v := range c.Variants {
			if v.Difficulty < 0.1 || v.Difficulty > 1.0 {
				return fmt.Errorf("concept %q variant %q has invalid difficulty %v (must be 0.1-1.0)", c.ID, v.Label, v.Difficulty)
			}
			if v.TimeThresh <= 0 {
				return fmt.Errorf("concept %q variant %q has invalid time_thresh %v", c.ID, v.Label, v.TimeThresh)
			}
			if v.Label == "" {
				return fmt.Errorf("concept %q variant missing label", c.ID)
			}
		}
		for i, kp := range c.KnowledgePoints {
			expectedOrdinal := i + 1
			if kp.Ordinal != expectedOrdinal {
				return fmt.Errorf("concept %q knowledge point %d has invalid ordinal %d (must be %d)", c.ID, i, kp.Ordinal, expectedOrdinal)
			}
			for _, kpid := range kp.KeyPrerequisites {
				if !ids[kpid] {
					return fmt.Errorf("concept %q knowledge point %d key_prerequisite %q does not exist", c.ID, kp.Ordinal, kpid)
				}
			}
		}
		// Grading type enum check (allow empty for test fixtures)
		allowedGrading := map[string]bool{
			"multiple_choice": true, "numeric": true, "symbolic": true, "complex": true,
			"expression": true, "ordering": true, "tuple": true, "polynomial": true, "comparison": true,
			"exact": true, "proof": true,
		}
		if c.GradingType != "" && !allowedGrading[c.GradingType] {
			return fmt.Errorf("concept %q has invalid grading_type %q", c.ID, c.GradingType)
		}
		if c.Domain == "" {
			return fmt.Errorf("concept %q has empty domain", c.ID)
		}
		if c.Label == "" {
			return fmt.Errorf("concept %q has empty label", c.ID)
		}
		if c.MasteryThreshold.Streak <= 0 {
			return fmt.Errorf("concept %q has invalid streak %d", c.ID, c.MasteryThreshold.Streak)
		}
		if c.MasteryThreshold.AvgTimeSeconds <= 0 {
			return fmt.Errorf("concept %q has invalid avg_time_seconds %v", c.ID, c.MasteryThreshold.AvgTimeSeconds)
		}
		if c.MasteryThreshold.AvgTimeSeconds > 300 {
			return fmt.Errorf("concept %q avg_time_seconds %v exceeds sanity cap 300s", c.ID, c.MasteryThreshold.AvgTimeSeconds)
		}
	}

	// Detect non-trivial interference groups (singletons are errors)
	groupCounts := make(map[string]int)
	for _, c := range raw {
		if c.InterferenceGroup != "" {
			groupCounts[c.InterferenceGroup]++
		}
	}
	for g, cnt := range groupCounts {
		if cnt < 2 {
			return fmt.Errorf("interference group %q is non-trivial: only %d member", g, cnt)
		}
	}

	// Detect cycles via topological sort (Kahn's), includes prerequisites + encompasses
	cmap := make(map[string]*Concept, len(raw))
	depMap := make(map[string][]string)
	inDegree := make(map[string]int, len(raw))
	for i := range raw {
		c := &raw[i]
		cmap[c.ID] = c
		inDegree[c.ID] = len(c.Prerequisites) + len(c.Encompasses)
	}
	for _, c := range raw {
		for _, pid := range c.Prerequisites {
			depMap[pid] = append(depMap[pid], c.ID)
		}
		for _, eid := range c.Encompasses {
			depMap[eid] = append(depMap[eid], c.ID)
		}
	}
	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	processed := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		processed++
		for _, dep := range depMap[id] {
			inDegree[dep]--
			if inDegree[dep] == 0 {
				queue = append(queue, dep)
			}
		}
	}
	if processed != len(raw) {
		return fmt.Errorf("concept graph contains a cycle (including encompasses)")
	}

	// Enforce density invariants on the full curriculum graph
	if len(raw) >= 1000 {
		totalInDegree := 0
		keyPrereqCount := 0
		encompassCount := 0
		for _, c := range raw {
			totalInDegree += len(c.Prerequisites) + len(c.Encompasses)
			if len(c.KeyPrerequisites) > 0 {
				keyPrereqCount++
			}
			if len(c.Encompasses) > 0 {
				encompassCount++
			}
		}
		meanInDegree := float64(totalInDegree) / float64(len(raw))
		if meanInDegree < 2.20 {
			return fmt.Errorf("curriculum mean in-degree %.2f is below density floor 2.20", meanInDegree)
		}
		keyPrereqPct := float64(keyPrereqCount) / float64(len(raw))
		if keyPrereqPct < 0.80 {
			return fmt.Errorf("curriculum key_prerequisites coverage %.1f%% is below 80.0%% floor", keyPrereqPct*100)
		}
		encompassPct := float64(encompassCount) / float64(len(raw))
		if encompassPct < 0.50 {
			return fmt.Errorf("curriculum encompasses coverage %.1f%% is below 50.0%% floor", encompassPct*100)
		}
	}

	return nil
}
