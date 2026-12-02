# Rosenbrock methods

A Rosenbrock method linearises the implicit equation around the current state, so each step needs one Jacobian and a sequence of linear solves. It keeps the stability of an implicit method without a nonlinear iteration.

## Linearisation

The right-hand side at the new time is replaced by its first-order Taylor expansion about the current state. The unknown new value then appears linearly and can be isolated by a matrix solve.

## Stage equations

Each stage solves a linear system with the same matrix, shifted by a stage coefficient. The right-hand sides differ, so one factorisation serves every stage of the step.

## Cost and use

The method needs one Jacobian evaluation and one factorisation per step rather than an iteration to convergence. That makes it attractive for stiff problems of moderate dimension, where a dense factorisation is affordable.

To check your understanding, expand the right-hand side, form the stage matrix and count the Jacobians.

Rosenbrock methods are the linear-implicit compromise between the robustness of a fully implicit method and the cost of an explicit one.

## Theorem (Rosenbrock methods avoid nonlinear solves)

A Rosenbrock step linearises the implicit equation about $y_n$:
$$(I-\gamma hJ_n)(y_{n+1}-y_n)=hf(t_n,y_n),\qquad J_n=\frac{\partial f}{\partial y}(t_n,y_n),$$
which costs one Jacobian and one linear solve per step, is L-stable for suitable $\gamma$, and needs no Newton iteration.

## Proof

Implicit Euler would require solving $y_{n+1}=y_n+hf(t_{n+1},y_{n+1})$ iteratively. Replacing $f(t_{n+1},y_{n+1})\approx f_n+J_n(y_{n+1}-y_n)$ turns it into the displayed linear system, whose solution differs from implicit Euler by $O(h^2)$ per step, so the order is preserved while the nonlinear solve disappears. Stability follows from the rational amplification factor $(1+(1-\gamma)z)/(1-\gamma z)$ with $\gamma$ in the L-stable range.

## Worked example

$y'=-100(y-\cos t)-\sin t$ at $t=0$, $y_0=1$, $h=0.01$, $\gamma=0.5$.

**Step 1.** $f_0=-100(1-1)-0=0$ and $J=-100$.

**Step 2.** The system is $(1+0.5)\,(y_1-1)=0$, so $y_1=1$: the stiff mode is annihilated.

**Step 3.** One step of the exact solution gives $\cos(0.01)\approx0.99995$, so the error is $5\times10^{-5}$.

**Answer.** $y_1=1.00000$ with a single linear solve.

**Check.** The amplification at $z=-1$ is $(1+0.5z)/(1-0.5z)=0.5/1.5=0.333$, decaying, as an L-stable method should.

### Common mistake

Reusing an old Jacobian for many steps without checking convergence. Linearly implicit methods tolerate this briefly, but a stale $J$ turns the L-stability into an unstable scheme on genuinely nonlinear problems.
