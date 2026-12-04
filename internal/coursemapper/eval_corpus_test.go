package coursemapper

import (
	"errors"
	"testing"
)

// Stage 2 evaluation corpus.
//
// Every document is authored for this repository from the structure of a
// typical university syllabus. No syllabus text is copied. The provenance of
// each document is recorded next to it, and the fixture is generated from the
// text below so the extractor input is reviewable in the diff.
//
// The corpus is deliberately small and labelled. It is a regression instrument,
// not a benchmark: it exists to make extraction and mapping quality measurable
// and to stop the specific failures recorded in docs/course-mapper.md from
// coming back.

type corpusMetaExpect struct {
	Title         string
	Code          string
	Institution   string
	Semester      string
	Instructor    string
	ExamDate      string
	Description   string // a distinctive phrase that must appear
	Department    string
	Prerequisites []string
}

type corpusAssessmentExpect struct {
	Name   string
	Weight string
	Date   string
}

type corpusTopicExpect struct {
	Name      string
	ConceptID string // empty with Unmatched means the honest answer is "no concept"
	Unmatched bool
}

type corpusExpect struct {
	Meta       corpusMetaExpect
	Objectives []string
	Assessment []corpusAssessmentExpect
	Topics     []corpusTopicExpect
	AdminNoise []string
	NeedsOCR   bool
	NoTopics   bool
}

type corpusDocument struct {
	ID         string
	Provenance string
	Build      func(t *testing.T) []byte
	Expect     corpusExpect
}

func stage2Corpus() []corpusDocument {
	return []corpusDocument{
		linearAlgebraCorpusDoc(),
		calculusCorpusDoc(),
		abstractAlgebraCorpusDoc(),
		realAnalysisCorpusDoc(),
		probabilityCorpusDoc(),
		odeComplexCorpusDoc(),
		noisyAdminCorpusDoc(),
		scannedCorpusDoc(),
	}
}

// Structure modelled on MIT OpenCourseWare 18.06 (course info, description,
// topic list, assessment table, textbook). Text is original.
func linearAlgebraCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "mit-1806-linear-algebra",
		Provenance: "Structure modelled on a public MIT OCW mathematics syllabus; " +
			"all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			p := newEvalPDFPage()
			p.text("Massachusetts Institute of Technology", 11)
			p.text("Department of Mathematics", 11)
			p.heading("18.06 Linear Algebra", 20)
			p.text("Fall 2026", 11)
			p.text("Instructor: Professor Ada Lovelace", 11)
			p.text("Course Meeting Times: MWF 11:00-12:00", 11)
			p.heading("Course Description", 16)
			p.text("This course covers matrix theory and linear algebra, emphasizing topics useful in other disciplines.", 11)
			p.heading("Prerequisites", 16)
			p.text("18.02 Calculus II", 11)
			p.heading("Topics", 16)
			p.text("- Vector spaces and their axioms", 11)
			p.text("- Matrix addition and scalar multiplication", 11)
			p.text("- Row reduction and echelon forms", 11)
			p.text("- Eigenvalues and eigenvectors", 11)
			p.text("- Inner products and orthogonality", 11)
			p.text("- Properties of determinants", 11)
			p.text("- Linear transformations", 11)
			p.heading("Assessment", 16)
			p.row([]string{"Component", "Weight", "Date"}, []float64{72, 300, 430}, 11)
			p.row([]string{"Problem sets", "30%", ""}, []float64{72, 300, 430}, 11)
			p.row([]string{"Midterm exam", "30%", "October 20, 2026"}, []float64{72, 300, 430}, 11)
			p.row([]string{"Final exam", "40%", "December 18, 2026"}, []float64{72, 300, 430}, 11)
			p.heading("Textbook", 16)
			p.text("Linear Algebra and Its Applications, fifth edition", 11)
			p.text("ISBN 978-0-321-98238-4", 11)
			return buildEvalPDF(t, []*evalPDFPage{p})
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "18.06 Linear Algebra",
				Code:        "18.06",
				Institution: "Massachusetts Institute of Technology",
				Semester:    "Fall 2026",
				Instructor:  "Professor Ada Lovelace",
				ExamDate:    "2026-12-18",
				Description: "matrix theory and linear algebra",
				Department:  "Department of Mathematics",
			},
			Topics: []corpusTopicExpect{
				{Name: "Vector spaces and their axioms", ConceptID: "linalg.space.axioms"},
				{Name: "Matrix addition and scalar multiplication", ConceptID: "linalg.matrix.add"},
				{Name: "Row reduction and echelon forms", ConceptID: "linalg.systems.row_reduction"},
				{Name: "Eigenvalues and eigenvectors", ConceptID: "linalg.eigen.concept"},
				{Name: "Inner products and orthogonality", ConceptID: "linalg.inner_product"},
				{Name: "Properties of determinants", ConceptID: "linalg.det.properties"},
				{Name: "Linear transformations", ConceptID: "linalg.lintrans.concept"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Problem sets", Weight: "30%"},
				{Name: "Midterm exam", Weight: "30%", Date: "2026-10-20"},
				{Name: "Final exam", Weight: "40%", Date: "2026-12-18"},
			},
			AdminNoise: []string{
				"Course Meeting Times: MWF 11:00-12:00",
				"ISBN 978-0-321-98238-4",
				"Fall 2026",
				"Instructor: Professor Ada Lovelace",
			},
		},
	}
}

// Structure modelled on a large public-university Calculus I syllabus with
// outcomes, a topic list, a weighted assessment table and a weekly schedule.
func calculusCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "stateu-math1a-calculus",
		Provenance: "Structure modelled on a public university Calculus I syllabus; " +
			"all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			elems := []evalDOCXElem{
				{Kind: "heading", Level: 1, Text: "Calculus I"},
				{Kind: "para", Text: "Example State University"},
				{Kind: "para", Text: "Course: MATH 1A"},
				{Kind: "para", Text: "Semester: Spring 2026"},
				{Kind: "para", Text: "Instructor: Dr. Grace Hopper"},
				{Kind: "heading", Level: 2, Text: "Course description"},
				{Kind: "para", Text: "A first course in differential and integral calculus of one variable, with applications to science and engineering."},
				{Kind: "heading", Level: 2, Text: "Learning outcomes"},
				{Kind: "bullet", Text: "Compute limits and decide where a function is continuous."},
				{Kind: "bullet", Text: "Differentiate algebraic and trigonometric functions."},
				{Kind: "bullet", Text: "Use derivatives to solve optimisation problems."},
				{Kind: "bullet", Text: "Evaluate definite integrals and apply the fundamental theorem of calculus."},
				{Kind: "heading", Level: 2, Text: "Topics"},
				{Kind: "bullet", Text: "Limits and continuity"},
				{Kind: "bullet", Text: "Derivatives"},
				{Kind: "bullet", Text: "Applications of differentiation"},
				{Kind: "bullet", Text: "Integration"},
				{Kind: "bullet", Text: "The fundamental theorem of calculus"},
				{Kind: "heading", Level: 2, Text: "Assessment"},
				{Kind: "table", Cells: []string{
					"Component|Weight|Date",
					"Homework|20%|",
					"Midterm exam|30%|March 5, 2026",
					"Final exam|50%|May 12, 2026",
				}},
				{Kind: "heading", Level: 2, Text: "Weekly schedule"},
				{Kind: "table", Cells: []string{
					"Week|Topic",
					"1|Limits and continuity",
					"2|Derivatives",
					"3|Applications of differentiation",
					"4|Integration",
				}},
			}
			return buildEvalDOCX(t, elems)
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Calculus I",
				Code:        "MATH 1A",
				Institution: "Example State University",
				Semester:    "Spring 2026",
				Instructor:  "Dr. Grace Hopper",
				ExamDate:    "2026-05-12",
				Description: "first course in differential and integral calculus",
			},
			Objectives: []string{
				"Compute limits and decide where a function is continuous.",
				"Differentiate algebraic and trigonometric functions.",
				"Use derivatives to solve optimisation problems.",
				"Evaluate definite integrals and apply the fundamental theorem of calculus.",
			},
			Topics: []corpusTopicExpect{
				{Name: "Limits and continuity", ConceptID: "calc.limit.concept"},
				{Name: "Derivatives", ConceptID: "calc.deriv.concept"},
				{Name: "Applications of differentiation", ConceptID: "calc.deriv.applications"},
				{Name: "Integration", ConceptID: "calc.integral.definite"},
				{Name: "The fundamental theorem of calculus", ConceptID: "calc.integral.ftc"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Homework", Weight: "20%"},
				{Name: "Midterm exam", Weight: "30%", Date: "2026-03-05"},
				{Name: "Final exam", Weight: "50%", Date: "2026-05-12"},
			},
			AdminNoise: []string{
				"Course: MATH 1A",
				"Semester: Spring 2026",
				"Instructor: Dr. Grace Hopper",
			},
		},
	}
}

// Structure modelled on a one-semester abstract algebra syllabus with nested
// topic headings. Includes one topic with no canonical concept, to check that
// the mapper reports an honest unmatched instead of a loose substitute.
func abstractAlgebraCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "abstract-algebra-nested",
		Provenance: "Structure modelled on a university abstract algebra syllabus; " +
			"all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			p := newEvalPDFPage()
			p.text("Example College", 11)
			p.heading("Abstract Algebra", 20)
			p.text("MATH 350", 11)
			p.text("Spring 2026", 11)
			p.text("Instructor: Dr. Emmy Noether", 11)
			p.heading("Course Description", 16)
			p.text("Groups, rings, fields and Galois theory, with an emphasis on proofs and examples.", 11)
			p.heading("Topics", 16)
			p.heading("Group Theory", 14)
			p.text("- Definition of a group", 11)
			p.text("- Group homomorphisms", 11)
			p.text("- Symmetric groups S_n", 11)
			p.heading("Ring Theory", 14)
			p.text("- Ideals in rings", 11)
			p.text("- Prime and maximal ideals", 11)
			p.text("- Principal ideal domains", 11)
			p.text("- Ring homomorphisms", 11)
			p.heading("Field Theory", 14)
			p.text("- Galois groups of polynomials", 11)
			p.heading("Assessment", 16)
			p.row([]string{"Problem sets", "40%"}, []float64{72, 300}, 11)
			p.row([]string{"Final exam", "60%", "May 6, 2026"}, []float64{72, 300, 430}, 11)
			return buildEvalPDF(t, []*evalPDFPage{p})
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Abstract Algebra",
				Code:        "MATH 350",
				Institution: "Example College",
				Semester:    "Spring 2026",
				Instructor:  "Dr. Emmy Noether",
				ExamDate:    "2026-05-06",
				Description: "Groups, rings, fields and Galois theory",
			},
			Topics: []corpusTopicExpect{
				{Name: "Group Theory", Unmatched: true},
				{Name: "Definition of a group", ConceptID: "abstract.group.def"},
				{Name: "Group homomorphisms", ConceptID: "abstract.group.homomorphism"},
				{Name: "Symmetric groups S_n", ConceptID: "abstract.group.symmetric"},
				{Name: "Ring Theory", Unmatched: true},
				{Name: "Ideals in rings", ConceptID: "abstract.rings.ideal"},
				{Name: "Prime and maximal ideals", ConceptID: "abstract.rings.prime_ideal"},
				{Name: "Principal ideal domains", ConceptID: "abstract.rings.pid"},
				{Name: "Ring homomorphisms", Unmatched: true},
				{Name: "Field Theory", Unmatched: true},
				{Name: "Galois groups of polynomials", ConceptID: "abstract.field.galois_group"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Problem sets", Weight: "40%"},
				{Name: "Final exam", Weight: "60%", Date: "2026-05-06"},
			},
			AdminNoise: []string{
				"Spring 2026",
				"Instructor: Dr. Emmy Noether",
				"Course Description",
			},
		},
	}
}

// Structure modelled on a two-column real analysis handout. The second page is
// laid out in two columns to exercise reading order.
func realAnalysisCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "real-analysis-two-column",
		Provenance: "Structure modelled on a university real analysis handout; " +
			"all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			p1 := newEvalPDFPage()
			p1.text("Example State University", 11)
			p1.heading("Real Analysis", 20)
			p1.text("MATH 421", 11)
			p1.text("Fall 2026", 11)
			p1.text("Instructor: Professor Karl Weierstrass", 11)
			p1.heading("Course Description", 16)
			p1.text("A rigorous treatment of sequences, series, continuity, differentiation and integration on the real line.", 11)
			p1.heading("Learning outcomes", 16)
			p1.text("- Prove convergence of sequences from the definition.", 11)
			p1.text("- Use compactness in proofs about continuous functions.", 11)
			p1.text("- Apply the fundamental theorem of calculus.", 11)
			p1.heading("Topics", 16)
			p2 := newEvalPDFPage()
			p2.row([]string{"Metric spaces", "Topological spaces"}, []float64{72, 320}, 11)
			p2.row([]string{"Convergence in metric spaces", "Compact sets"}, []float64{72, 320}, 11)
			p2.row([]string{"Compactness and Heine-Borel", "Connected spaces"}, []float64{72, 320}, 11)
			p2.row([]string{"Connected sets", "Quotient topology"}, []float64{72, 320}, 11)
			p2.row([]string{"Continuity and its algebra", "Path-connected spaces"}, []float64{72, 320}, 11)
			return buildEvalPDF(t, []*evalPDFPage{p1, p2})
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Real Analysis",
				Code:        "MATH 421",
				Institution: "Example State University",
				Semester:    "Fall 2026",
				Instructor:  "Professor Karl Weierstrass",
				Description: "rigorous treatment of sequences, series, continuity",
			},
			Objectives: []string{
				"Prove convergence of sequences from the definition.",
				"Use compactness in proofs about continuous functions.",
				"Apply the fundamental theorem of calculus.",
			},
			Topics: []corpusTopicExpect{
				{Name: "Metric spaces", ConceptID: "ra.metric.spaces"},
				{Name: "Convergence in metric spaces", ConceptID: "ra.metric.convergence"},
				{Name: "Compactness and Heine-Borel", ConceptID: "ra.limit.compact"},
				{Name: "Connected sets", ConceptID: "ra.limit.connected"},
				{Name: "Continuity and its algebra", ConceptID: "ra.limit.continuity"},
				{Name: "Topological spaces", ConceptID: "topo.basics.spaces"},
				{Name: "Compact sets", ConceptID: "topo.compact"},
				{Name: "Connected spaces", ConceptID: "topo.connected"},
				{Name: "Quotient topology", ConceptID: "topo.quotient"},
				{Name: "Path-connected spaces", ConceptID: "topo.connected.path"},
			},
			AdminNoise: []string{
				"Fall 2026",
				"Instructor: Professor Karl Weierstrass",
			},
		},
	}
}

// Structure modelled on a probability and statistics syllabus with a weighted
// assessment table and a weekly schedule table.
func probabilityCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "probability-statistics-docx",
		Provenance: "Structure modelled on a university probability and statistics syllabus; " +
			"all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			elems := []evalDOCXElem{
				{Kind: "heading", Level: 1, Text: "Probability and Statistics"},
				{Kind: "para", Text: "Example University"},
				{Kind: "para", Text: "Course: STAT 210"},
				{Kind: "para", Text: "Semester: Spring 2026"},
				{Kind: "para", Text: "Instructor: Dr. Andrey Kolmogorov"},
				{Kind: "heading", Level: 2, Text: "Course description"},
				{Kind: "para", Text: "An introduction to probability models, random variables, inference and regression for students in the applied sciences."},
				{Kind: "heading", Level: 2, Text: "Learning outcomes"},
				{Kind: "bullet", Text: "Model a random experiment with a probability space."},
				{Kind: "bullet", Text: "Compute expectations and variances of random variables."},
				{Kind: "bullet", Text: "Construct and interpret confidence intervals."},
				{Kind: "heading", Level: 2, Text: "Topics"},
				{Kind: "bullet", Text: "Probability axioms"},
				{Kind: "bullet", Text: "Random variables"},
				{Kind: "bullet", Text: "The binomial distribution"},
				{Kind: "bullet", Text: "The normal distribution"},
				{Kind: "bullet", Text: "The central limit theorem"},
				{Kind: "bullet", Text: "Confidence intervals"},
				{Kind: "bullet", Text: "Hypothesis testing"},
				{Kind: "bullet", Text: "The least-squares regression line"},
				{Kind: "heading", Level: 2, Text: "Assessment"},
				{Kind: "table", Cells: []string{
					"Component|Weight|Date",
					"Homework|20%|",
					"Midterm exam|30%|March 10, 2026",
					"Final exam|50%|May 8, 2026",
				}},
				{Kind: "heading", Level: 2, Text: "Weekly schedule"},
				{Kind: "table", Cells: []string{
					"Week|Topic",
					"1|Probability axioms",
					"2|Random variables",
					"3|The binomial distribution",
					"4|The normal distribution",
				}},
			}
			return buildEvalDOCX(t, elems)
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Probability and Statistics",
				Code:        "STAT 210",
				Institution: "Example University",
				Semester:    "Spring 2026",
				Instructor:  "Dr. Andrey Kolmogorov",
				ExamDate:    "2026-05-08",
				Description: "probability models, random variables, inference",
			},
			Objectives: []string{
				"Model a random experiment with a probability space.",
				"Compute expectations and variances of random variables.",
				"Construct and interpret confidence intervals.",
			},
			Topics: []corpusTopicExpect{
				{Name: "Probability axioms", ConceptID: "prob.space.axioms"},
				{Name: "Random variables", ConceptID: "prob.rv.definition"},
				{Name: "The binomial distribution", ConceptID: "prob.dist.binomial"},
				{Name: "The normal distribution", ConceptID: "prob.dist.normal"},
				{Name: "The central limit theorem", ConceptID: "prob.limit.clt"},
				{Name: "Confidence intervals", ConceptID: "stat.infer.confidence"},
				{Name: "Hypothesis testing", ConceptID: "stat.infer.hypothesis"},
				{Name: "The least-squares regression line", ConceptID: "stat.reg.least_squares"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Homework", Weight: "20%"},
				{Name: "Midterm exam", Weight: "30%", Date: "2026-03-10"},
				{Name: "Final exam", Weight: "50%", Date: "2026-05-08"},
			},
			AdminNoise: []string{
				"Course: STAT 210",
				"Semester: Spring 2026",
				"Instructor: Dr. Andrey Kolmogorov",
			},
		},
	}
}

// Structure modelled on a combined differential equations and complex analysis
// syllabus.
func odeComplexCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "ode-complex-analysis",
		Provenance: "Structure modelled on a university differential equations and " +
			"complex analysis syllabus; all prose and topic lines authored for this repository.",
		Build: func(t *testing.T) []byte {
			p := newEvalPDFPage()
			p.text("Example Institute of Technology", 11)
			p.heading("Differential Equations and Complex Analysis", 20)
			p.text("MATH 330", 11)
			p.text("Spring 2026", 11)
			p.text("Instructor: Professor Augustin-Louis Cauchy", 11)
			p.heading("Course Description", 16)
			p.text("Solution methods for ordinary differential equations and an introduction to analytic functions and residues.", 11)
			p.heading("Topics", 16)
			p.text("- What is a differential equation", 11)
			p.text("- Separable differential equations", 11)
			p.text("- Laplace transforms", 11)
			p.text("- Systems of differential equations", 11)
			p.text("- Analytic functions", 11)
			p.text("- Cauchy integral formula", 11)
			p.text("- Laurent series", 11)
			p.text("- Residues and the residue theorem", 11)
			p.heading("Assessment", 16)
			p.row([]string{"Homework", "25%"}, []float64{72, 300}, 11)
			p.row([]string{"Midterm exam", "35%", "March 12, 2026"}, []float64{72, 300, 430}, 11)
			p.row([]string{"Final exam", "40%", "May 14, 2026"}, []float64{72, 300, 430}, 11)
			return buildEvalPDF(t, []*evalPDFPage{p})
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Differential Equations and Complex Analysis",
				Code:        "MATH 330",
				Institution: "Example Institute of Technology",
				Semester:    "Spring 2026",
				Instructor:  "Professor Augustin-Louis Cauchy",
				ExamDate:    "2026-05-14",
				Description: "ordinary differential equations",
			},
			Topics: []corpusTopicExpect{
				{Name: "What is a differential equation", ConceptID: "ode.basics.concept"},
				{Name: "Separable differential equations", ConceptID: "ode.first_order.separable"},
				{Name: "Laplace transforms", ConceptID: "ode.transforms.laplace"},
				{Name: "Systems of differential equations", ConceptID: "ode.adv.systems"},
				{Name: "Analytic functions", ConceptID: "complex.adv.analytic"},
				{Name: "Cauchy integral formula", ConceptID: "complex.integral.cauchy_formula"},
				{Name: "Laurent series", ConceptID: "complex.series.laurent"},
				{Name: "Residues and the residue theorem", ConceptID: "complex.adv.residue"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Homework", Weight: "25%"},
				{Name: "Midterm exam", Weight: "35%", Date: "2026-03-12"},
				{Name: "Final exam", Weight: "40%", Date: "2026-05-14"},
			},
			AdminNoise: []string{
				"Spring 2026",
				"Instructor: Professor Augustin-Louis Cauchy",
			},
		},
	}
}

// A two-page document dominated by administrative text: repeated header and
// footer, grade scale, office hours, email, ISBN, timestamp and copyright.
// Only the four topic bullets are mathematical content.
func noisyAdminCorpusDoc() corpusDocument {
	return corpusDocument{
		ID: "noisy-administrative-syllabus",
		Provenance: "Synthetic document built from common administrative patterns " +
			"observed in public syllabi; no text copied.",
		Build: func(t *testing.T) []byte {
			p1 := newEvalPDFPage()
			p1.text("Course Syllabus", 10)
			p1.text("Example University", 11)
			p1.heading("Numerical Analysis", 20)
			p1.text("MATH 360", 11)
			p1.text("Fall 2026", 11)
			p1.text("Instructor: Professor Carl Friedrich Gauss", 11)
			p1.text("Office Hours: Tuesday 2:00-3:00, Room 401", 11)
			p1.text("Email: gauss@example.edu", 11)
			p1.text("11/28/26, 8:08 AM", 10)
			p1.heading("Course Description", 16)
			p1.text("Numerical methods for interpolation, integration and the solution of linear systems.", 11)
			p1.heading("Grading Policy", 16)
			p1.row([]string{"A", "88.0 - 100%"}, []float64{72, 160}, 11)
			p1.row([]string{"B", "78.0 - 87.9%"}, []float64{72, 160}, 11)
			p1.row([]string{"C", "68.0 - 77.9%"}, []float64{72, 160}, 11)
			p1.text("Copyright 2026 Example University. All rights reserved.", 9)
			p2 := newEvalPDFPage()
			p2.text("Course Syllabus", 10)
			p2.heading("Topics", 16)
			p2.text("- Lagrange interpolation", 11)
			p2.text("- Numerical integration", 11)
			p2.text("- Finite differences for numerical derivatives", 11)
			p2.text("- Stability of an algorithm", 11)
			p2.text("Final exam: December 16, 2026", 11)
			p2.text("ISBN 978-0-13-468599-1", 9)
			p2.text("Proud member of the Open Education Consortium", 9)
			p2.text("Page 2 of 2", 9)
			return buildEvalPDF(t, []*evalPDFPage{p1, p2})
		},
		Expect: corpusExpect{
			Meta: corpusMetaExpect{
				Title:       "Numerical Analysis",
				Code:        "MATH 360",
				Institution: "Example University",
				Semester:    "Fall 2026",
				Instructor:  "Professor Carl Friedrich Gauss",
				ExamDate:    "2026-12-16",
				Description: "Numerical methods for interpolation",
			},
			Topics: []corpusTopicExpect{
				{Name: "Lagrange interpolation", ConceptID: "numa.interp.lagrange"},
				{Name: "Numerical integration", ConceptID: "calc.integral.numerical"},
				{Name: "Finite differences for numerical derivatives", ConceptID: "numa.diff.finite"},
				{Name: "Stability of an algorithm", ConceptID: "numa.errors.stability"},
			},
			Assessment: []corpusAssessmentExpect{
				{Name: "Final exam", Weight: "", Date: "2026-12-16"},
			},
			AdminNoise: []string{
				"Course Syllabus",
				"Office Hours: Tuesday 2:00-3:00, Room 401",
				"Email: gauss@example.edu",
				"11/28/26, 8:08 AM",
				"A 88.0 - 100%",
				"Copyright 2026 Example University. All rights reserved.",
				"ISBN 978-0-13-468599-1",
				"Proud member of the Open Education Consortium",
				"Page 2 of 2",
			},
		},
	}
}

func scannedCorpusDoc() corpusDocument {
	return corpusDocument{
		ID:         "scanned-image-only",
		Provenance: "Synthetic PDF with no text operators, representing a scanned page.",
		Build: func(t *testing.T) []byte {
			p := newEvalPDFPage()
			return buildEvalPDF(t, []*evalPDFPage{p})
		},
		Expect: corpusExpect{NeedsOCR: true, NoTopics: true},
	}
}

// The metrics harness is a test so it runs in CI and cannot silently rot.
// The numbers it prints are the ones quoted in docs/course-mapper.md.
func TestStage2EvaluationCorpus(t *testing.T) {
	dag := mustLoadDAG(t)
	mapper := NewMapper(dag)
	agg := &evalAggregate{}
	for _, doc := range stage2Corpus() {
		data := doc.Build(t)
		extracted, contentType, err := Extract(data, 200)
		if doc.Expect.NeedsOCR {
			if err != nil {
				t.Fatalf("%s: expected empty document without hard error, got %v", doc.ID, err)
			}
			if extracted == nil || !extracted.NeedsOCR || extracted.EmptyReason != EmptyReasonNoText {
				t.Fatalf("%s: scanned document was not marked NeedsOCR/no_text: %+v", doc.ID, extracted)
			}
			t.Logf("%s: OCR required (content type %s)", doc.ID, contentType)
			continue
		}
		if err != nil && !errors.Is(err, ErrNoTopics) {
			t.Fatalf("%s: extraction failed: %v", doc.ID, err)
		}
		if extracted == nil {
			t.Fatalf("%s: extraction returned no document", doc.ID)
		}
		if contentType == "" {
			t.Fatalf("%s: no content type", doc.ID)
		}
		mapped := mapper.MapDocument(extracted)
		result := scoreCorpusDocument(doc, extracted, mapped, dag)
		agg.add(result)
		t.Log(result.report(doc.ID))
	}
	t.Log(agg.report())

	// Aggregate acceptance targets from the Stage 2 work package.
	if agg.topicPrecision() < 0.95 {
		t.Errorf("topic precision %.3f is below 0.95", agg.topicPrecision())
	}
	if agg.topicRecall() < 0.90 {
		t.Errorf("topic recall %.3f is below 0.90", agg.topicRecall())
	}
	if agg.topicF1() < 0.92 {
		t.Errorf("topic F1 %.3f is below 0.92", agg.topicF1())
	}
	if agg.highConfidencePrecision() < 0.95 {
		t.Errorf("high-confidence mapping precision %.3f is below 0.95", agg.highConfidencePrecision())
	}
	if agg.highConfidenceFalsePositiveRate() > 0.05 {
		t.Errorf("high-confidence false-positive rate %.3f is above 0.05", agg.highConfidenceFalsePositiveRate())
	}
	if agg.unmatchedAccuracy() < 0.90 {
		t.Errorf("unmatched classification accuracy %.3f is below 0.90", agg.unmatchedAccuracy())
	}
	if agg.adminFalsePositiveRate() > 0.02 {
		t.Errorf("administrative false-positive rate %.3f is above 0.02", agg.adminFalsePositiveRate())
	}
}
