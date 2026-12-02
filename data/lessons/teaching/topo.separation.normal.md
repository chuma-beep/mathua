# Normal spaces

## Separating Closed Sets

A space is normal when any two disjoint closed sets can be placed in disjoint open neighbourhoods. Equivalently, for every closed set A contained in an open set U, there is an open set V with A contained in V and the closure of V contained in U.

Normality is a separation axiom, stronger than Hausdorff in the presence of suitable hypotheses but not comparable in general. Metric spaces are normal, compact Hausdorff spaces are normal, and every closed subspace of a normal space is normal.

The definition is about closed sets rather than points. That is why normality interacts so well with Urysohn functions and with partitions of unity. It is also why normality can fail in products and quotients even when the factors are well behaved.

## Normality and Other Separation Axioms

A normal T1 space is called T4. Normality alone does not imply Hausdorff, so the T1 hypothesis is needed for the familiar separation consequences. With T1, normal spaces separate points from closed sets and admit Urysohn functions.

The implications form a small hierarchy. Metric implies normal, compact Hausdorff implies normal, and normal plus second countable implies metrizable under the Urysohn metrization theorem. None of these implications reverses in general.

Counterexamples are important. The Sorgenfrey plane is a product of two normal spaces and is not normal. The Niemytzki plane is another standard example. These show that normality is not productive and is not inherited by arbitrary subspaces.

## Examples and Counterexamples

The real line, every metric space and every compact Hausdorff space are normal. A discrete space is normal. A finite T1 space is discrete and therefore normal. These examples cover most of the spaces encountered in a first course.

Failures of normality usually involve a large product or a topology with too many open sets. The Sorgenfrey plane is the standard product counterexample. The space of countable ordinals is normal but its product with itself is not.

When a proof needs normality, check the hypothesis explicitly. Compact Hausdorff is enough, metric is enough, and a closed subspace of a normal space is enough. Do not assume that an open subspace or an arbitrary quotient preserves the property.

## Theorem

**Theorem.** Every metric space is normal: if $A,B$ are disjoint closed sets, there are disjoint open $U \supseteq A$, $V \supseteq B$.

## Proof

Define $f(x) = d(x,A) = \inf\{d(x,a) : a \in A\}$ and similarly $g(x)=d(x,B)$. Both are continuous, since $|d(x,A)-d(y,A)| \le d(x,y)$. For a closed set $A$, $d(x,A)=0$ iff $x \in A$.

Now $A$ and $B$ are disjoint and closed, so no point has $f(x)=g(x)=0$. Set
$$ U = \{x : f(x) < g(x)\}, \qquad V = \{x : g(x) < f(x)\}. $$
Both are open because $f-g$ is continuous. If $a \in A$ then $f(a)=0$ and $g(a)>0$ (as $a \notin B$), so $a \in U$; symmetrically $B \subseteq V$. And $U \cap V = \emptyset$ since no point can satisfy both strict inequalities. $\square$

The same distance functions give Urysohn's lemma directly in metric spaces: $x \mapsto f(x)/(f(x)+g(x))$ is continuous, $0$ on $A$, $1$ on $B$.

## Worked example

Separate $A=\{(0,0)\}$ and $B=\{(x,y) : x \ge 1\}$ in $\mathbb{R}^2$.

**Step 1.** $f(x,y) = \sqrt{x^2+y^2}$ and $g(x,y) = \max(0,\,1-x)$.

**Step 2.** $U=\{f<g\}$ contains the origin and $V=\{g<f\}$ contains the half-plane $x\ge 1$.

**Step 3.** The point $(0.5,0)$ has $f=0.5$ and $g=0.5$, so it lies in neither; the sets are separated by the circle of radius $1/2$ and the line $x=1/2$.

**Answer.** $U$ and $V$ are disjoint open neighbourhoods, with a gap between them.

**Check.** Any point with $f=g$ is on the bisector of the two closed sets, which is exactly the gap the construction leaves.

### Counterexample

The Sorgenfrey line (basis $[a,b)$) is normal, but its square, the Sorgenfrey plane, is not. The antidiagonal $L=\{(x,-x)\}$ is closed and discrete in the subspace topology, and the sets $A=\{(x,-x) : x \in \mathbb{Q}\}$ and $B=\{(x,-x) : x \notin \mathbb{Q}\}$ are disjoint closed subsets of the plane with no disjoint open neighbourhoods, because any basic rectangle meeting one meets the other. So normality is not productive, which is why the metrization theorems ask for a countable base rather than for separation axioms alone.
