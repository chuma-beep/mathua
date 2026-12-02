# Alternating direction method of multipliers

ADMM splits a problem into two blocks that are solved one at a time, and ties them together with a dual update. It is useful exactly when each block is easy alone and the coupling makes the pair hard together.

## The split and the augmented Lagrangian

Write the problem as

\[
\min_{x,z} f(x) + g(z) \quad \text{subject to } Ax + Bz = c.
\]

The variables are separated in the objective and coupled only by the linear constraint. The augmented Lagrangian, in scaled form with dual variable \(u = y/\rho\), is

\[
L_\rho(x,z,u) = f(x) + g(z) + \frac{\rho}{2}\lVert Ax + Bz - c + u \rVert_2^2 .
\]

The quadratic term is the augmented penalty. With the unscaled multiplier \(y = \rho u\), completing the square gives
\[
y^{\top}(Ax+Bz-c) + \frac{\rho}{2}\lVert Ax+Bz-c\rVert_2^2
= \frac{\rho}{2}\lVert Ax+Bz-c+u\rVert_2^2 - \frac{\rho}{2}\lVert u\rVert_2^2,
\]
and the last term does not depend on \(x\) or \(z\). The parameter \(\rho > 0\) sets how strongly a violation is punished. The scaling absorbs the multiplier into \(u\), which is why the updates below carry no separate \(y\).

## The three updates

Each iteration performs one minimisation per block, then a dual ascent step:

\[
\begin{aligned}
x^{k+1} &= \arg\min_x \; f(x) + \frac{\rho}{2}\lVert A x + B z^k - c + u^k \rVert_2^2, \\
z^{k+1} &= \arg\min_z \; g(z) + \frac{\rho}{2}\lVert A x^{k+1} + B z - c + u^k \rVert_2^2, \\
u^{k+1} &= u^k + A x^{k+1} + B z^{k+1} - c .
\end{aligned}
\]

The \(x\)-update uses the previous \(z\), the \(z\)-update uses the new \(x\), and the dual step adds the current constraint residual. That asymmetry is the "alternating" in the name: it is what keeps each subproblem in one block.

**Example.** Take the consensus problem

\[
\min_{x,z} (x-3)^2 + (z+1)^2 \quad \text{subject to } x - z = 0,
\]

so \(f(x) = (x-3)^2\), \(g(z) = (z+1)^2\), \(A = 1\), \(B = -1\), \(c = 0\). With \(\rho = 1\) the three updates are

\[
x^{k+1} = \frac{6 + z^k - u^k}{3}, \qquad
z^{k+1} = \frac{x^{k+1} + u^k - 2}{3}, \qquad
u^{k+1} = u^k + x^{k+1} - z^{k+1}.
\]

Starting from \(x^0 = z^0 = u^0 = 0\):

\[
x^1 = 2, \quad z^1 = 0, \quad u^1 = 2, \qquad
x^2 = \tfrac{4}{3}, \quad z^2 = \tfrac{4}{9}, \quad u^2 = \tfrac{26}{9}.
\]

Each number is obtained by substituting into the update above: \(x^1 = (6+0-0)/3 = 2\), then \(z^1 = (2+0-2)/3 = 0\), then \(u^1 = 0+2-0 = 2\), and in the second sweep \(x^2 = (6+0-2)/3 = 4/3\), \(z^2 = (4/3+2-2)/3 = 4/9\), \(u^2 = 2+4/3-4/9 = 26/9\). The constraint residual after two sweeps is \(x^2 - z^2 = 8/9\), so the constraint is not yet satisfied exactly. The blocks move from \(2\) and \(0\) toward the common minimiser \(x = z = 1\), obtained by minimising \((x-3)^2 + (x+1)^2\).

## Residuals, stopping and convergence

Two residuals measure progress. The primal residual is the constraint violation,

\[
r^{k+1} = A x^{k+1} + B z^{k+1} - c,
\]

and the dual residual is the change in the \(z\)-block that the dual update has not yet absorbed,

\[
s^{k+1} = \rho A^{\top} B \left( z^{k+1} - z^k \right).
\]

In the example, \(A = 1\) and \(B = -1\), so \(s^{k+1} = \rho(z^k - z^{k+1})\). The primal residuals are \(r^1 = 2\) and \(r^2 = 8/9\), and the dual residual at the second sweep is \(s^2 = z^1 - z^2 = -4/9\). A standard stopping test is

\[
\lVert r^{k+1} \rVert \le \varepsilon_{\text{pri}}
\quad \text{and} \quad
\lVert s^{k+1} \rVert \le \varepsilon_{\text{dual}},
\]

with the tolerances scaled by the sizes of \(Ax\), \(Bz\) and \(c\) so the test is invariant to units.

Convergence is not automatic. A sufficient condition is that \(f\) and \(g\) are convex, closed and proper, and that the constraint matrix has full column rank in the relevant blocks, so each subproblem has a unique solution. Without convexity, or with a rank deficiency that allows the objective to drift along the null space, the iterates can diverge or cycle; the algorithm is a method for a class of problems, not a general solver.

**Penalty trade-off.** Raising \(\rho\) punishes constraint violations more strongly and can reduce the primal residual quickly, but it also makes the quadratic term dominate the \(x\)-update, so that subproblem becomes ill-conditioned and the dual residual falls slowly. Neither a very small nor a very large fixed \(\rho\) is good. Practical implementations monitor \(r\) and \(s\) and rescale \(\rho\) — for instance multiplying it by a constant when one residual is much larger than the other, and dividing \(u\) by the same factor to keep the scaled form consistent.

## Worked example

Run two ADMM iterations on \(\min\tfrac12(x-3)^2+|x|\) with \(\rho=1\), starting from \(z=0\), \(u=0\).

**Step 1. First \(x\)-update.** \(x=(3+\rho(z-u))/(1+\rho)=1.5\).

**Step 2. First \(z\)-update.** \(z=\mathrm{soft}(x+u,1/\rho)=\mathrm{soft}(1.5,1)=0.5\).

**Step 3. First dual update.** \(u=u+x-z=1.0\).

**Step 4. Second iteration.** \(x=(3+0.5-1)/2=1.25\), \(z=\mathrm{soft}(2.25,1)=1.25\), \(u=1.0\).

**Answer.** The iterates move towards \(x=2\), the true minimiser.

**Check.** At \(x=2\) the subgradient condition \(x-3+\partial|x|\ni0\) holds because \(2-3+1=0\).

## Derivation

ADMM minimises the augmented Lagrangian \(\tfrac12(x-3)^2+|z|+u(x-z)+\tfrac{\rho}{2}(x-z)^2\) by alternating exact minimisation in \(x\), a proximal step in \(z\), and a dual ascent in \(u\). The quadratic term keeps the subproblems strictly convex even when the original problem is not.

### Common mistake

Choosing a huge penalty to force agreement quickly. The \(x\) and \(z\) iterates then agree but the dual variable converges slowly, and the total iteration count rises.
