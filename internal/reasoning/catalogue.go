package reasoning

import "fmt"

// catalogue is the whole Reasoning Lab. It is private and deterministic: the
// same exercise is served to every learner, so a shared link and a test case
// name the same thing.
//
// Every entry is an original problem statement and original wording. The
// provenance names the classical result the exercise is built on; it does not
// reproduce a textbook's text. The twelve proof-order exercises are drawn from
// the current data-structures-and-algorithms concepts so a learner can move
// between the practice feed and the lab without a second vocabulary.
var catalogue = []Exercise{
	// Assumption identification.
	{
		ID:           "reason.assumption.binary_search",
		Title:        "What binary search assumes",
		ConceptID:    "dsa.search.binary",
		ConceptLabel: "Binary search and ordered-search invariants",
		KPOrdinal:    1,
		KPLabel:      "The halving argument",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for binary search to find the target in a sorted array in O(log n) time.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, binary search",
			Note:        "The conditions, wording and distractors were written for this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "The array is sorted in nondecreasing order."},
			{ID: "o2", Text: "Every key in the array is distinct."},
			{ID: "o3", Text: "The array is stored in contiguous memory."},
			{ID: "o4", Text: "Each comparison discards half of the remaining window."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleNecessary,
			"o2": RoleIrrelevant,
			"o3": RoleIrrelevant,
			"o4": RoleSufficient,
		},
	},
	{
		ID:           "reason.assumption.merge_recurrence",
		Title:        "The merge-sort recurrence",
		ConceptID:    "dsa.sorting.merge",
		ConceptLabel: "Merge sort: merging, stability and recurrence",
		KPOrdinal:    2,
		KPLabel:      "The recurrence",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for merge sort to run in O(n log n) time.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, merge sort",
			Note:        "The recurrence conditions and their wording are original to this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "The two recursive halves each have size at most ceil(n/2)."},
			{ID: "o2", Text: "Merging two sorted halves takes O(n) time."},
			{ID: "o3", Text: "The input array is already sorted."},
			{ID: "o4", Text: "The recursion depth is O(log n)."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleSufficient,
			"o2": RoleNecessary,
			"o3": RoleIrrelevant,
			"o4": RoleNecessary,
		},
	},
	{
		ID:           "reason.assumption.union_find",
		Title:        "The union-find amortized bound",
		ConceptID:    "dsa.sets.unionfind",
		ConceptLabel: "Union-find with ranking and path compression",
		KPOrdinal:    3,
		KPLabel:      "Path compression and amortized time",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for a sequence of m union-find operations to cost O(m alpha(n)) amortized time.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, disjoint sets",
			Note:        "The conditions and the amortized framing are original to this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "Union by rank is used."},
			{ID: "o2", Text: "Path compression is used."},
			{ID: "o3", Text: "The cost is amortized over a sequence of operations."},
			{ID: "o4", Text: "The elements are labelled with integers."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleNecessary,
			"o2": RoleNecessary,
			"o3": RoleNecessary,
			"o4": RoleIrrelevant,
		},
	},
	{
		ID:           "reason.assumption.dijkstra",
		Title:        "When Dijkstra returns shortest paths",
		ConceptID:    "dsa.graphs.shortest",
		ConceptLabel: "Dijkstra's algorithm and shortest paths",
		KPOrdinal:    2,
		KPLabel:      "Correctness assumptions",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for Dijkstra's algorithm to return shortest-path distances from a source.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, Dijkstra's algorithm and shortest paths",
			Note:        "The conditions and the contrast with a strictly positive weight assumption were written for this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "Every edge weight is nonnegative."},
			{ID: "o2", Text: "Every edge weight is strictly positive."},
			{ID: "o3", Text: "The graph is connected."},
			{ID: "o4", Text: "All edge weights are integers."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleNecessary,
			"o2": RoleSufficient,
			"o3": RoleIrrelevant,
			"o4": RoleIrrelevant,
		},
	},
	{
		ID:           "reason.assumption.avl_height",
		Title:        "What keeps an AVL tree shallow",
		ConceptID:    "dsa.trees.balanced",
		ConceptLabel: "Balanced search trees",
		KPOrdinal:    2,
		KPLabel:      "Height bounds",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for an AVL tree with n nodes to have height O(log n).",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, balanced search trees",
			Note:        "The conditions and the complete-tree contrast are original to this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "The balance factor of every node is at most one in absolute value."},
			{ID: "o2", Text: "Every level except possibly the last is completely filled."},
			{ID: "o3", Text: "The keys are integers."},
			{ID: "o4", Text: "Every node stores a pointer to its parent."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleNecessary,
			"o2": RoleSufficient,
			"o3": RoleIrrelevant,
			"o4": RoleIrrelevant,
		},
	},
	{
		ID:           "reason.assumption.kruskal",
		Title:        "What Kruskal's algorithm needs",
		ConceptID:    "dsa.graphs.mst",
		ConceptLabel: "Kruskal's and Prim's minimum spanning trees",
		KPOrdinal:    2,
		KPLabel:      "Kruskal and Prim",
		Kind:         KindAssumption,
		Prompt:       "Select every condition that is necessary for Kruskal's algorithm to return a minimum spanning tree.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, minimum spanning trees",
			Note:        "The conditions and the tie-handling contrast are original to this exercise.",
		},
		Options: []Option{
			{ID: "o1", Text: "The edges are considered in nondecreasing weight order."},
			{ID: "o2", Text: "All edge weights are distinct."},
			{ID: "o3", Text: "The graph is connected."},
			{ID: "o4", Text: "A union-find structure detects whether an edge closes a cycle."},
		},
		AssumptionRoles: map[string]Role{
			"o1": RoleNecessary,
			"o2": RoleIrrelevant,
			"o3": RoleNecessary,
			"o4": RoleSufficient,
		},
	},

	// Counterexample selection.
	{
		ID:           "reason.counterexample.stable_sort",
		Title:        "Not every O(n log n) sort is stable",
		ConceptID:    "dsa.sorting.heap",
		ConceptLabel: "Heaps, heapsort and priority queues",
		KPOrdinal:    2,
		KPLabel:      "Sift-down and heapsort",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that every comparison sort running in O(n log n) time is stable?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, sorting",
			Note:        "The claim and the four algorithms were chosen for this exercise; the wording is original.",
		},
		Options: []Option{
			{ID: "c1", Text: "Heapsort."},
			{ID: "c2", Text: "Merge sort."},
			{ID: "c3", Text: "Insertion sort."},
			{ID: "c4", Text: "Bubble sort."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: false},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: false, ConclusionHold: true},
			"c4": {HypothesesHold: false, ConclusionHold: true},
		},
	},
	{
		ID:           "reason.counterexample.bfs_vs_dfs",
		Title:        "BFS and DFS can build different trees",
		ConceptID:    "dsa.graphs.traversal",
		ConceptLabel: "Breadth-first and depth-first traversal",
		KPOrdinal:    1,
		KPLabel:      "Breadth-first search",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that breadth-first search and depth-first search always build the same tree from the same start vertex?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, graph traversal",
			Note:        "The four small graphs and the BFS/DFS comparison are original to this exercise.",
		},
		Options: []Option{
			{ID: "c1", Text: "A path on four vertices, searched from one end."},
			{ID: "c2", Text: "A star with three leaves, searched from the centre."},
			{ID: "c3", Text: "A four-vertex cycle, searched from one vertex."},
			{ID: "c4", Text: "A graph with one vertex and no edges."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: true},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: true, ConclusionHold: false},
			"c4": {HypothesesHold: true, ConclusionHold: true},
		},
	},
	{
		ID:           "reason.counterexample.asymptotic_constants",
		Title:        "Asymptotic order is not a stopwatch",
		ConceptID:    "dsa.foundations.cost",
		ConceptLabel: "Cost models and asymptotic notation",
		KPOrdinal:    2,
		KPLabel:      "Asymptotic classes",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that an O(n log n) algorithm is faster than an O(n^2) algorithm on every input?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, asymptotic notation",
			Note:        "The constant-factor comparison and the four cases are original to this exercise.",
		},
		Options: []Option{
			{ID: "c1", Text: "An O(n log n) algorithm with a large constant factor on an input of size 10, compared with an O(n^2) algorithm with a small constant factor."},
			{ID: "c2", Text: "An O(n log n) algorithm and an O(n^2) algorithm on an input of size 10^9, with constants chosen so the O(n log n) algorithm is faster."},
			{ID: "c3", Text: "Two algorithms with the same O(n log n) complexity."},
			{ID: "c4", Text: "An O(n^2) algorithm and an O(n^3) algorithm on a large input."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: false},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: false, ConclusionHold: true},
			"c4": {HypothesesHold: false, ConclusionHold: true},
		},
	},
	{
		ID:           "reason.counterexample.bst_height",
		Title:        "A binary search tree can be a path",
		ConceptID:    "dsa.trees.bst",
		ConceptLabel: "Binary search trees",
		KPOrdinal:    3,
		KPLabel:      "Deletion and height",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that every binary search tree with n nodes has height O(log n)?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, binary search trees",
			Note:        "The insertion order and the comparison trees are original to this exercise.",
		},
		Options: []Option{
			{ID: "c1", Text: "Insert the keys 1, 2, ..., n in increasing order."},
			{ID: "c2", Text: "Build a perfectly balanced tree from the same keys."},
			{ID: "c3", Text: "Build an AVL tree from the same keys."},
			{ID: "c4", Text: "Build a complete binary tree from the same keys."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: false},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: true, ConclusionHold: true},
			"c4": {HypothesesHold: true, ConclusionHold: true},
		},
	},
	{
		ID:           "reason.counterexample.hash_worst_case",
		Title:        "Hash lookup is not worst-case constant",
		ConceptID:    "dsa.hashing",
		ConceptLabel: "Hash tables, load factor and amortized resizing",
		KPOrdinal:    2,
		KPLabel:      "Collisions and chaining",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that every hash-table lookup takes O(1) time in the worst case?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, hash tables",
			Note:        "The collision scenario and the comparison cases are original to this exercise.",
		},
		Options: []Option{
			{ID: "c1", Text: "A table in which every key hashes to the same bucket."},
			{ID: "c2", Text: "A table with a perfect hash function and load factor one."},
			{ID: "c3", Text: "A table that stores exactly one key."},
			{ID: "c4", Text: "A chained table in which every bucket contains at most one key."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: false},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: true, ConclusionHold: true},
			"c4": {HypothesesHold: true, ConclusionHold: true},
		},
	},
	{
		ID:           "reason.counterexample.bfs_weighted",
		Title:        "BFS is not shortest-path on weighted graphs",
		ConceptID:    "dsa.graphs.shortest",
		ConceptLabel: "Dijkstra's algorithm and shortest paths",
		KPOrdinal:    2,
		KPLabel:      "Correctness assumptions",
		Kind:         KindCounterexample,
		Prompt:       "Which example disproves the claim that a breadth-first search tree is always a shortest-path tree in a graph with positive edge weights?",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, shortest paths",
			Note:        "The weighted triangle and the unweighted contrasts were written for this exercise.",
		},
		Options: []Option{
			{ID: "c1", Text: "A triangle with edge weights 1, 1 and 10, searched from an endpoint of the heavy edge."},
			{ID: "c2", Text: "An unweighted graph."},
			{ID: "c3", Text: "A tree with arbitrary positive weights."},
			{ID: "c4", Text: "A graph in which every edge has the same positive weight."},
		},
		CounterexampleVerdicts: map[string]Verdict{
			"c1": {HypothesesHold: true, ConclusionHold: false},
			"c2": {HypothesesHold: true, ConclusionHold: true},
			"c3": {HypothesesHold: true, ConclusionHold: true},
			"c4": {HypothesesHold: true, ConclusionHold: true},
		},
	},

	// Proof order.
	{
		ID:           "reason.proof.binary_search",
		Title:        "Binary search keeps the target in the window",
		ConceptID:    "dsa.search.binary",
		ConceptLabel: "Binary search and ordered-search invariants",
		KPOrdinal:    2,
		KPLabel:      "The bound invariant",
		Kind:         KindProofOrder,
		Prompt:       "Order the steps that prove binary search returns the index of a target that occurs in a sorted array.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, binary search and loop invariants",
			Note:        "The statements are original summaries written for this exercise; no textbook text is copied.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Assume the array A is sorted in nondecreasing order and the target t occurs in A."},
			{ID: "s2", Text: "Maintain that if t occurs in A, its index lies in the current window [lo, hi]."},
			{ID: "s3", Text: "Compare t with A[mid] and discard the half that cannot contain t."},
			{ID: "s4", Text: "The discarded half cannot contain t because the array is sorted."},
			{ID: "s5", Text: "The window shrinks at every step, so it eventually has one element; the invariant then puts t there."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.merge_sort",
		Title:        "Merge sort by induction",
		ConceptID:    "dsa.sorting.merge",
		ConceptLabel: "Merge sort: merging, stability and recurrence",
		KPOrdinal:    1,
		KPLabel:      "The merge step",
		Kind:         KindProofOrder,
		Prompt:       "Order the induction that proves merge sort sorts every input array.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, merge sort",
			Note:        "The induction and its wording are original to this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "For an array of length zero or one, there is nothing to sort, so the claim holds."},
			{ID: "s2", Text: "Assume merge sort correctly sorts every array shorter than n."},
			{ID: "s3", Text: "Split the array into two halves, each shorter than n."},
			{ID: "s4", Text: "By the induction hypothesis, each half is sorted after the recursive calls."},
			{ID: "s5", Text: "Merging two sorted halves produces a sorted array."},
			{ID: "s6", Text: "The base case and the induction step together prove that every array is sorted."},
		},
		Dependencies: []Dependency{
			// The base case precedes the induction hypothesis in the natural
			// presentation. Without this edge a topological order could state the
			// base case immediately before the conclusion, which is valid logic but
			// reads as an afterthought.
			{From: "s1", To: "s2"},
			{From: "s1", To: "s6"},
			{From: "s2", To: "s4"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
			{From: "s5", To: "s6"},
		},
	},
	{
		ID:           "reason.proof.quick_sort",
		Title:        "Quicksort after partitioning",
		ConceptID:    "dsa.sorting.quick",
		ConceptLabel: "Quicksort: partitioning and expected time",
		KPOrdinal:    1,
		KPLabel:      "Partitioning",
		Kind:         KindProofOrder,
		Prompt:       "Order the steps that show quicksort sorts an array once its two recursive calls return.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, quicksort",
			Note:        "The partition argument is stated in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "For an array of length zero or one, there is nothing to sort, so the claim holds."},
			{ID: "s2", Text: "Choose a pivot and partition the array into elements at most the pivot and elements greater than it."},
			{ID: "s3", Text: "After partitioning, the pivot is in its final sorted position."},
			{ID: "s4", Text: "Recursively sort the parts on either side of the pivot."},
			{ID: "s5", Text: "By induction, each recursive call returns a sorted part."},
			{ID: "s6", Text: "The sorted left part, the pivot and the sorted right part together form the sorted array."},
		},
		Dependencies: []Dependency{
			// As with merge sort, put the base case before the induction step.
			{From: "s1", To: "s2"},
			{From: "s1", To: "s6"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
			{From: "s5", To: "s6"},
		},
	},
	{
		ID:           "reason.proof.heap_order",
		Title:        "Why heapify restores a heap",
		ConceptID:    "dsa.sorting.heap",
		ConceptLabel: "Heaps, heapsort and priority queues",
		KPOrdinal:    2,
		KPLabel:      "Sift-down and heapsort",
		Kind:         KindProofOrder,
		Prompt:       "Order the steps that prove heapify restores the max-heap property after one node changes.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, heaps and heapify",
			Note:        "The case split and the running-time conclusion are original to this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Assume the left and right subtrees of node i are already max-heaps."},
			{ID: "s2", Text: "If A[i] is at least both children, the subtree at i is already a max-heap."},
			{ID: "s3", Text: "Otherwise swap A[i] with its larger child and continue at that child."},
			{ID: "s4", Text: "The swap restores the heap property at i and leaves the untouched subtree unchanged."},
			{ID: "s5", Text: "The process follows one path to a leaf, so it takes O(log n) time."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.comparison_lower_bound",
		Title:        "The comparison-sorting lower bound",
		ConceptID:    "dsa.sorting.lower_bound",
		ConceptLabel: "The comparison-sorting lower bound",
		KPOrdinal:    2,
		KPLabel:      "The height bound",
		Kind:         KindProofOrder,
		Prompt:       "Order the decision-tree argument for the comparison-sorting lower bound on n distinct keys.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, the comparison-sort lower bound",
			Note:        "The decision-tree steps are paraphrased in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "A comparison sort learns about the input only from the outcomes of comparisons between keys."},
			{ID: "s2", Text: "A decision tree of height h has at most 2^h leaves, because each comparison has two outcomes."},
			{ID: "s3", Text: "The tree needs at least n! leaves to distinguish all n! orders of n distinct keys."},
			{ID: "s4", Text: "Therefore 2^h is at least n!, so h is at least log2(n!)."},
			{ID: "s5", Text: "Stirling's estimate gives h = Omega(n log n), so every comparison sort needs that many comparisons in the worst case."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.hash_lookup",
		Title:        "Expected lookup cost in a hash table",
		ConceptID:    "dsa.hashing",
		ConceptLabel: "Hash tables, load factor and amortized resizing",
		KPOrdinal:    1,
		KPLabel:      "Load factor",
		Kind:         KindProofOrder,
		Prompt:       "Order the expected-cost argument for a chained hash table.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, hash tables with chaining",
			Note:        "The load-factor argument is written in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Assume a hash function maps each key to one of m buckets and collisions are stored in a list."},
			{ID: "s2", Text: "A lookup scans only the list in the bucket chosen by the key's hash."},
			{ID: "s3", Text: "Under simple uniform hashing, the expected length of that list is the load factor alpha = n/m."},
			{ID: "s4", Text: "The expected cost of an unsuccessful lookup is therefore 1 + alpha."},
			{ID: "s5", Text: "If resizing keeps alpha bounded by a constant, lookup is O(1) in expectation."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.bst_search",
		Title:        "The binary-search-tree ordering invariant",
		ConceptID:    "dsa.trees.bst",
		ConceptLabel: "Binary search trees",
		KPOrdinal:    2,
		KPLabel:      "Search and insertion",
		Kind:         KindProofOrder,
		Prompt:       "Order the steps that justify one search in a binary search tree.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, binary search trees",
			Note:        "The invariant and its explanation are original to this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Assume the tree satisfies the binary-search-tree ordering at every node."},
			{ID: "s2", Text: "At a node with key k, every key in the left subtree is less than k and every key in the right subtree is greater."},
			{ID: "s3", Text: "If the target is less than k the search moves left; if it is greater the search moves right."},
			{ID: "s4", Text: "The ordering invariant says the target cannot be in the subtree that was skipped."},
			{ID: "s5", Text: "Each step descends one level, so the search finds the target or reaches a null child within the height of the tree."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.avl_height",
		Title:        "The height of an AVL tree",
		ConceptID:    "dsa.trees.balanced",
		ConceptLabel: "Balanced search trees",
		KPOrdinal:    2,
		KPLabel:      "Height bounds",
		Kind:         KindProofOrder,
		Prompt:       "Order the argument that an AVL tree with n nodes has height O(log n).",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, balanced search trees",
			Note:        "The recurrence and the Fibonacci comparison are written in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "An AVL tree keeps the heights of the left and right subtrees of every node within one."},
			{ID: "s2", Text: "Let N(h) be the minimum number of nodes in an AVL tree of height h."},
			{ID: "s3", Text: "Such a tree has a root, one subtree of height h-1 and another of height at least h-2, so N(h) is at least 1 + N(h-1) + N(h-2)."},
			{ID: "s4", Text: "That recurrence grows at least as fast as the Fibonacci numbers, so N(h) is at least c times phi^h for some constants c > 0 and phi > 1."},
			{ID: "s5", Text: "Therefore h is O(log n), and every AVL operation that follows one root-to-leaf path is O(log n)."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.union_find_rank",
		Title:        "Union by rank bounds the tree height",
		ConceptID:    "dsa.sets.unionfind",
		ConceptLabel: "Union-find with ranking and path compression",
		KPOrdinal:    2,
		KPLabel:      "Union by rank",
		Kind:         KindProofOrder,
		Prompt:       "Order the argument that union by rank keeps a union-find tree shallow.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, disjoint sets",
			Note:        "The rank argument is stated in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Represent each set by a rooted tree and store a rank at each root."},
			{ID: "s2", Text: "Union by rank attaches the tree with smaller rank below the tree with larger rank."},
			{ID: "s3", Text: "A node's depth increases only when its tree is attached below a tree of at least the same rank."},
			{ID: "s4", Text: "Each time a node's depth increases, the rank of the root above it strictly increases; a rank-r root has at least 2^r nodes, so the height is at most log n."},
			{ID: "s5", Text: "Before path compression is added, find therefore takes O(log n) time."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.bfs_distance",
		Title:        "Breadth-first search finds shortest paths",
		ConceptID:    "dsa.graphs.traversal",
		ConceptLabel: "Breadth-first and depth-first traversal",
		KPOrdinal:    1,
		KPLabel:      "Breadth-first search",
		Kind:         KindProofOrder,
		Prompt:       "Order the argument that the distance BFS records is the shortest-path distance in an unweighted graph.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, breadth-first search",
			Note:        "The level argument is paraphrased in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Run BFS from the source s and record dist[v] when v is first discovered."},
			{ID: "s2", Text: "BFS discovers vertices in nondecreasing order of dist."},
			{ID: "s3", Text: "An edge from a vertex at level k discovers its neighbours at level at most k+1."},
			{ID: "s4", Text: "Any path from s to v has length at least dist[v], because each edge changes the level by at most one."},
			{ID: "s5", Text: "The BFS tree path to v has length dist[v], so dist[v] is the shortest-path distance."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.dijkstra",
		Title:        "Dijkstra settles distances in order",
		ConceptID:    "dsa.graphs.shortest",
		ConceptLabel: "Dijkstra's algorithm and shortest paths",
		KPOrdinal:    1,
		KPLabel:      "The greedy invariant",
		Kind:         KindProofOrder,
		Prompt:       "Order the argument that Dijkstra's algorithm finalises each distance correctly.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, Dijkstra's algorithm",
			Note:        "The nonnegative-weight argument is written in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Assume every edge weight is nonnegative and initialise the source to 0 and every other vertex to infinity."},
			{ID: "s2", Text: "At each step, remove the unsettled vertex u with the smallest tentative distance."},
			{ID: "s3", Text: "Every path from the source to u must leave the settled set through a vertex whose distance is at least dist[u]."},
			{ID: "s4", Text: "Because weights are nonnegative, no later path can improve dist[u], so that distance is final."},
			{ID: "s5", Text: "Relax every edge out of u and repeat; when every vertex is settled, every distance is shortest."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
	{
		ID:           "reason.proof.kruskal",
		Title:        "Kruskal and the cut property",
		ConceptID:    "dsa.graphs.mst",
		ConceptLabel: "Kruskal's and Prim's minimum spanning trees",
		KPOrdinal:    1,
		KPLabel:      "Cuts and the greedy choice",
		Kind:         KindProofOrder,
		Prompt:       "Order the cut-property argument that Kruskal's algorithm builds a minimum spanning tree.",
		Origin: Provenance{
			SourceTitle: "CLRS, Introduction to Algorithms, minimum spanning trees",
			Note:        "The cut argument is stated in original wording for this exercise.",
		},
		Steps: []Step{
			{ID: "s1", Text: "Sort the edges by nondecreasing weight."},
			{ID: "s2", Text: "Consider the next edge e; if its endpoints lie in different components, add e to the forest."},
			{ID: "s3", Text: "The cut formed by one of those components has e as a lightest edge crossing it."},
			{ID: "s4", Text: "By the cut property, some minimum spanning tree contains e."},
			{ID: "s5", Text: "After all edges are considered, the chosen edges form a spanning tree of minimum total weight."},
		},
		Dependencies: []Dependency{
			{From: "s1", To: "s2"},
			{From: "s2", To: "s3"},
			{From: "s3", To: "s4"},
			{From: "s4", To: "s5"},
		},
	},
}

// Catalogue returns the validated exercise list. Every slice and map is copied
// so a caller cannot mutate the package's copy.
func Catalogue() ([]Exercise, error) {
	out := make([]Exercise, len(catalogue))
	for i := range catalogue {
		out[i] = cloneExercise(catalogue[i])
		if err := out[i].Validate(); err != nil {
			return nil, fmt.Errorf("reasoning catalogue: %w", err)
		}
	}
	return out, nil
}

// Lookup returns one validated exercise by id.
func Lookup(id string) (*Exercise, bool) {
	for i := range catalogue {
		if catalogue[i].ID == id {
			e := cloneExercise(catalogue[i])
			if err := e.Validate(); err != nil {
				return nil, false
			}
			return &e, true
		}
	}
	return nil, false
}

func cloneExercise(e Exercise) Exercise {
	out := e
	out.Options = append([]Option(nil), e.Options...)
	out.Steps = append([]Step(nil), e.Steps...)
	out.Dependencies = append([]Dependency(nil), e.Dependencies...)
	if e.AssumptionRoles != nil {
		out.AssumptionRoles = make(map[string]Role, len(e.AssumptionRoles))
		for id, role := range e.AssumptionRoles {
			out.AssumptionRoles[id] = role
		}
	}
	if e.CounterexampleVerdicts != nil {
		out.CounterexampleVerdicts = make(map[string]Verdict, len(e.CounterexampleVerdicts))
		for id, verdict := range e.CounterexampleVerdicts {
			out.CounterexampleVerdicts[id] = verdict
		}
	}
	return out
}
