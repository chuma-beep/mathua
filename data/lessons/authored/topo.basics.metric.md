# Metric spaces

A metric keeps only the properties of distance that proofs about limits actually use. Once those properties are fixed, closeness, convergence and continuity can be stated on any set, with no coordinates and no picture.

## Definition and Axioms

A **metric** on a set \(X\) is a function \(d: X \times X \to \mathbb{R}\) such that for all \(x, y, z \in X\):

1. **Identity:** \(d(x,y) = 0\) if and only if \(x = y\).
2. **Symmetry:** \(d(x,y) = d(y,x)\).
3. **Triangle inequality:** \(d(x,z) \le d(x,y) + d(y,z)\).

**Proposition.** Every metric satisfies \(d(x,y) \ge 0\).

*Proof.* Taking \(z = x\) in the triangle inequality and using symmetry,

\[
0 = d(x,x) \le d(x,y) + d(y,x) = 2d(x,y),
\]

so \(d(x,y) \ge 0\). \(\square\)

Listing non-negativity as an axiom is therefore redundant, and the redundancy hides which conditions carry the content: identity fixes when the distance is zero, symmetry says direction does not matter and the triangle inequality is the only axiom that couples three points.

Some texts replace identity by the pair \(d(x,x) = 0\) and \(d(x,y) > 0\) for \(x \ne y\). The two formulations are equivalent, because \(d(x,y) = 0\) with \(x \ne y\) is exactly what the second formulation forbids.

A **metric space** is a pair \((X,d)\). The same set can carry many metrics, and the choice of metric is part of the structure, not a convention.

## Checking the Axioms

**The discrete metric.** On any set \(X\), define

\[
d(x,y) = \begin{cases} 0 & x = y, \\ 1 & x \ne y. \end{cases}
\]

Identity and symmetry are immediate. For the triangle inequality, if \(x = z\) then the left side is \(0\) and there is nothing to prove. If \(x \ne z\), then \(y\) differs from at least one of \(x\) and \(z\), so the right side is at least \(1\), which equals the left side. Hence \(d\) is a metric. It is the metric of pure distinctness: every two different points are equally far apart.

**The taxicab metric.** On \(\mathbb{R}^2\), define

\[
d_1\bigl((x_1,x_2),(y_1,y_2)\bigr) = |x_1-y_1| + |x_2-y_2|.
\]

The sum is zero exactly when both terms are zero, which proves identity; symmetry is built into the absolute values. For the triangle inequality, apply the real-line inequality \(|a+b| \le |a| + |b|\) to the first coordinate,

\[
|x_1-z_1| = |(x_1-y_1) + (y_1-z_1)| \le |x_1-y_1| + |y_1-z_1|,
\]

and to the second coordinate, then add the two inequalities. This proves the axiom for every triple of points at once.

**Example.** As a worked instance, \(P = (1,2)\) and \(Q = (4,6)\) satisfy

\[
d_1(P,Q) = |1-4| + |2-6| = 3 + 4 = 7.
\]

The Euclidean metric gives \(d_2(P,Q) = \sqrt{3^2 + 4^2} = 5\) and the sup metric gives \(d_\infty(P,Q) = \max(3,4) = 4\). All three are metrics on the same set, and they disagree about which points are close. Nothing in the definition chooses one.

**Counterexample.** On \(X = \mathbb{R}\), the formula \(d(x,y) = (x-y)^2\) satisfies identity and symmetry, yet it fails the triangle inequality: \(d(0,2) = 4\) while \(d(0,1) + d(1,2) = 1 + 1 = 2\). Squaring the distance is not a relabelling of it, and the triangle inequality is exactly what rules the formula out.

A weaker structure drops the identity axiom. On \(\mathbb{R}\), set \(d(x,y) = 0\) when \(\lfloor x \rfloor = \lfloor y \rfloor\) and \(d(x,y) = 1\) otherwise. Distinct points in the same unit interval, such as \(0.2\) and \(0.7\), then have distance \(0\). Symmetry holds and the triangle inequality holds because the value depends only on the integer part of each point. This is a **pseudometric**: two different points can be indistinguishable, and the open sets it defines identify them.

## Open Balls and Why the Axioms Matter

For \(x \in X\) and \(r > 0\), the **open ball** of radius \(r\) about \(x\) is

\[
B(x,r) = \{\, y \in X : d(x,y) < r \,\}.
\]

In the discrete metric, \(B(x,1) = \{x\}\), because every other point is at distance \(1\), while \(B(x,2) = X\), because \(1 < 2\). In the taxicab plane, \(B((0,0),2)\) is the diamond with vertices \((2,0)\), \((0,2)\), \((-2,0)\) and \((0,-2)\); in the Euclidean plane the same radius gives a disk. The ball is where the metric becomes visible.

Balls also show why the axioms are exactly the right ones. A sequence converges to \(x\) precisely when every ball about \(x\) contains all but finitely many terms:

\[
x_n \to x \quad \Longleftrightarrow \quad \text{for every } r > 0 \text{ there is } N \text{ with } x_n \in B(x,r) \text{ for all } n \ge N.
\]

A map \(f: X \to Y\) between metric spaces is continuous at \(x\) precisely when

\[
\text{for every } \varepsilon > 0 \text{ there is } \delta > 0 \text{ such that } d_X(x,y) < \delta \implies d_Y(f(x),f(y)) < \varepsilon,
\]

which says \(f(B_X(x,\delta)) \subseteq B_Y(f(x),\varepsilon)\). Both definitions use only the three axioms, through the ball. That is the sense in which the axioms generate the whole theory: open sets are unions of balls, closed sets are their complements and compactness is a covering by balls.

The metric still carries more than topology needs. Replacing \(d\) by \(\min(d,1)\) keeps every ball of radius at most \(1\) and therefore keeps the same open sets, so the same continuous maps and the same convergent sequences, while changing every distance larger than \(1\). Topology is what survives that change: it keeps the open sets and forgets the scale.
