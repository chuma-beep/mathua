# Connected components

## Components as Equivalence Classes

Declare two points equivalent when some connected subset contains both. The relation is reflexive because a singleton is connected, symmetric by definition, and transitive because the union of two connected sets that meet is connected. The equivalence classes are the connected components.

Each component is connected, and distinct components are separated. In fact every component is closed, because the closure of a connected set is connected. A space is connected exactly when it has one component.

Components give a canonical decomposition of a space into connected pieces. The decomposition is not usually a quotient map in the naive sense, but it is well behaved for locally connected spaces, where components are also open.

## Counting Components

Counting components is often easier than proving connectedness directly. A disjoint union of k nonempty connected spaces has k components. A circle has one component, two disjoint circles have two, and a space with an isolated point has at least one component consisting of that point alone.

Removing points can change the count. The real line is connected, but removing n distinct points leaves n plus one open intervals, hence n plus one components. Removing a closed interval from the line leaves two unbounded components.

Products behave predictably when the factors are nonempty. The product of a space with k components and a space with m components has k times m components, because a product is connected exactly when both factors are connected.

## Components and Continuity

A continuous map sends connected sets to connected sets, so it sends each component into a single component of the target. This gives a necessary condition for continuity and a quick way to rule out maps that would split a component.

The converse fails: a map that preserves components need not be continuous. Components are a coarse invariant, and many different maps preserve them. Stronger invariants such as path components or homology are needed when the component count is not enough.

In a locally connected space, components and path components coincide and are open. In the topologist's sine curve they do not coincide: the space is connected but has two path components. That example is the standard warning against treating the two notions as interchangeable.

## Theorem

**Theorem.** Let $X$ be a topological space. The connected components of $X$ form a partition of $X$, and each component is closed in $X$.

## Proof

Write $x \sim y$ when some connected subset of $X$ contains both. The relation is reflexive and symmetric. For transitivity, if $A$ is connected and contains $x, y$, and $B$ is connected and contains $y, z$, then $A \cup B$ is connected: a separation of $A \cup B$ would restrict to separations of $A$ and of $B$, forcing one side to miss $A$ and the other to miss $B$, and then the side containing $y$ would contradict one of them. Since $A \cup B$ contains $x$ and $z$, $x \sim z$. The classes are the components, so they partition $X$.

For closedness, let $C$ be a component. If $C$ is empty there is nothing to prove, so take $x \in \overline{C}$. The set $C \cup \{x\}$ is connected: if $U, V$ separated it, $C$ would lie in one of them, say $C \subseteq U$, and then $x \in \overline{C} \subseteq \overline{U}$, while $V$ is open and disjoint from $C$, so $V \cap \overline{C} = \varnothing$ and $x \notin V$, a contradiction. Hence $C \cup \{x\}$ is a connected set containing $x$ and every point of $C$, so $x \in C$. Therefore $\overline{C} = C$.

## Worked example

Let $X = \mathbb{R} \setminus \{0\}$ with the subspace topology.

**Step 1.** $(-\infty, 0)$ is an interval, hence connected, and so is $(0, \infty)$.

**Step 2.** These two sets are disjoint and their union is $X$.

**Step 3.** No connected set meets both: such a set would contain, by the intermediate value property of connected subsets of $\mathbb{R}$, a point mapping to $0$, which is not in $X$.

**Answer.** The components are $(-\infty,0)$ and $(0,\infty)$. Each is open and closed in $X$, and $X$ has exactly two components.

**Check.** $\mathbb{R} \setminus \{0\}$ has two path components as well, matched by $t \mapsto -t$ and $t \mapsto t$ on $(-\infty,0)$ and $(0,\infty)$ respectively.

### Counterexample

Components need not be open, and a component need not be a single point of a discrete space. In $X = \mathbb{Q}$ with the subspace topology, the only connected subsets are single points: if $p < q$ are rational, choose an irrational $r$ with $p < r < q$, and then $(-\infty, r) \cap \mathbb{Q}$ and $(r, \infty) \cap \mathbb{Q}$ separate $\{p, q\}$. So every component of $\mathbb{Q}$ is a singleton, yet no singleton is open in $\mathbb{Q}$, because every interval around a rational contains another rational.
