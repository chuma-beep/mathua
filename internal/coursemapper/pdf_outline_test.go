package coursemapper

import (
	"strings"
	"testing"
)

// A real course guide prints a contents page with dot leaders and page
// numbers. The glyph reader sees every printed line, so this parser is the
// only thing standing between the learner and 300 staff names, references and
// prose fragments presented as mathematical topics.
func TestParseOutlineTopicsFromContents(t *testing.T) {
	text := `Contents
Vectors
1.1 Introduction . . . 8
1.2 Objectives . . . 8
1.3 Main Contents . . . 9
1.3.1 Physical Quantities . . . 9
1.3.2 Geometrical Representation of Vectors in 1-
3 dimensions . . . 9
2 Additions of Vectors
2.2.1 Sum of a Number of Vectors . . . 16
3.3.1 Component of an given vector . . . 20
`
	topics := parseOutlineTopics(text)
	if len(topics) != 6 {
		t.Fatalf("got %d topics, want 6: %+v", len(topics), topics)
	}
	byName := map[string]ExtractedTopic{}
	for _, topic := range topics {
		byName[topic.Name] = topic
	}
	if _, ok := byName["Introduction"]; ok {
		t.Fatal("generic section Introduction became a topic")
	}
	physical, ok := byName["Physical Quantities"]
	if !ok {
		t.Fatalf("missing Physical Quantities in %+v", byName)
	}
	if physical.Parent != "Vectors" {
		t.Errorf("Physical Quantities parent = %q, want Vectors", physical.Parent)
	}
	sum, ok := byName["Sum of a Number of Vectors"]
	if !ok {
		t.Fatalf("missing Sum of a Number of Vectors in %+v", byName)
	}
	if sum.Parent != "Additions of Vectors" {
		t.Errorf("Sum parent = %q, want Additions of Vectors", sum.Parent)
	}
	geo, ok := byName["Geometrical Representation of Vectors in 1-3 dimensions"]
	if !ok {
		t.Fatalf("wrapped TOC entry was not joined: %+v", byName)
	}
	if strings.Contains(geo.Name, ". .") || strings.Contains(geo.Name, " 9") {
		t.Errorf("page number or dot leader survived: %q", geo.Name)
	}
}

func TestObjectivesFromPopplerStopsAtMainContent(t *testing.T) {
	text := `1.2 Objectives
In this unit, you shall learn the following:
i Physical quantities
ii Geometric representation of vectors in 1 - 3 dimension.
iii Two equal vector.
iv Types of vector.
1.3 Main Contents
Physical quantities can be classified into two main classes.
`
	objectives := objectivesFromPoppler(text)
	if len(objectives) != 4 {
		t.Fatalf("got %d objectives, want 4: %+v", len(objectives), objectives)
	}
	if objectives[3].Value != "Types of vector." {
		t.Errorf("last objective = %q", objectives[3].Value)
	}
	for _, objective := range objectives {
		if strings.Contains(strings.ToLower(objective.Value), "classified") {
			t.Errorf("body text leaked into objectives: %q", objective.Value)
		}
	}
}

func TestRepairAssessmentFromPopplerAddsAssignments(t *testing.T) {
	meta := &CourseMeta{}
	repairAssessmentFromPoppler(meta, `Assessment
Assignments Four assignments, Best three marks of the four count at 30% of course marks
Final Examination 70% of overall course marks`)
	if len(meta.AssessmentItems) != 2 {
		t.Fatalf("got %d assessment items, want 2: %+v", len(meta.AssessmentItems), meta.AssessmentItems)
	}
	weights := map[string]string{}
	for _, item := range meta.AssessmentItems {
		weights[item.Name] = item.Weight
	}
	if weights["Assignments"] != "30%" {
		t.Errorf("Assignments weight = %q, want 30%%", weights["Assignments"])
	}
	if weights["Final Examination"] != "70%" {
		t.Errorf("Final Examination weight = %q, want 70%%", weights["Final Examination"])
	}
}

func TestCleanTopicNameRepairsSoftHyphen(t *testing.T) {
	got := cleanTopicName("Gradient (gradient, angle of slope, and equa-tion of a straight line)")
	if strings.Contains(got, "equa-tion") {
		t.Errorf("soft hyphen survived: %q", got)
	}
	if !strings.Contains(got, "equation") {
		t.Errorf("hyphen was not repaired: %q", got)
	}
}
