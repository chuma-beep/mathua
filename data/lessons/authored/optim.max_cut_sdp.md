# The max-cut relaxation

Max cut is written as a quadratic over signs, and its semidefinite relaxation replaces the signs with unit vectors. The relaxation supplies an upper bound that a rounding step turns into a cut.

## The cut as a quadratic

Assigning a sign to each vertex, the weight of the cut is one quarter of the sum over edges of the squared difference of the signs. Expanding it gives a quadratic form in the sign vector.

## The relaxation

The sign vector becomes a matrix constrained to be positive semidefinite with a unit diagonal. The relaxation maximises the same linear objective over that larger set.

## The rounding bound

A random hyperplane through the unit vectors cuts an edge with a probability set by the angle between its endpoints. That argument gives the approximation guarantee.

To check your understanding, sum the weights of crossing edges, compute the quadratic objective and subtract the cut value from the bound.

The relaxation bounds the cut from above. Comparing that bound with a rounded cut measures how much the relaxation gives away.

## Worked example

Maximise the cut of the triangle \(K_3\) with unit edge weights.

**Step 1.** A cut separates the vertices into two groups; with three vertices the best split is \(2\) against \(1\), cutting the two edges that leave the single vertex. So the true maximum is \(2\).

**Step 2.** Write the relaxation. For signs \(x_i \in \{\pm1\}\), a cut edge contributes \((1 - x_ix_j)/2\). With \(X = xx^\top\), the relaxation replaces \(x_ix_j\) by \(X_{ij}\) and imposes \(\operatorname{diag} X = \mathbf{1}\), \(X \succeq 0\):
\[
\text{maximise } \tfrac12 \sum_{i<j} (1 - X_{ij}).
\]

**Step 3.** Take \(X = 1.5I - 0.5J\). Its diagonal entries are \(1.5 - 0.5 = 1\), and its eigenvalues are \(1.5 - 1.5 = 0\) and \(1.5\), so it is positive semidefinite.

**Step 4.** The off-diagonal sum is \(3 \cdot (-0.5) = -1.5\), so the relaxation value is \(\tfrac12(3 + 1.5) = 2.25 = 9/4\), and no larger value is attainable because \(X \succeq 0\) with unit diagonal forces \(\sum_{i<j} X_{ij} \ge -1.5\).

**Answer.** SDP bound \(2.25\), true optimum \(2\), ratio \(0.889\).

**Check.** The Goemans-Williamson guarantee is \(0.878\), and \(2/2.25 \approx 0.889\) is above it, as it must be for this instance.

## Derivation

The relaxation is the dual of a semidefinite program whose feasible set is the elliptope of correlation matrices. Random hyperplane rounding maps a factor \(X = VV^\top\) to signs by drawing \(r \sim N(0,I)\) and setting \(x_i = \operatorname{sign}(v_i^\top r)\). The probability that edge \(ij\) is cut is \(\arccos(X_{ij})/\pi\), and comparing that with \((1 - X_{ij})/2\) over \(X_{ij} \in [-1,1]\) gives the \(0.878\) factor. The bound is tight in the limit on graphs built from long odd cycles.

### Common mistake

Assuming the relaxation is exact for bipartite graphs and therefore always equal to the cut. It is exact for bipartite graphs, since a rank-one optimum exists, but not in general; the triangle above is the smallest counterexample.
