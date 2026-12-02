# Armijo sufficient decrease

The Armijo condition requires a sufficient decrease in the objective along the search direction. It rules out steps that are too long to help and too short to make progress.

## Statement

\(f(x+\alpha p)\le f(x)+c\alpha\nabla f(x)^{T}p\) with a small constant \(c\), typically \(10^{-4}\). The right side is a line with slight negative slope.

## Backtracking

Starting from \(\alpha=1\), the step is multiplied by a factor \(\rho\in(0,1)\) until the condition holds. Each trial costs one function evaluation.

## Why it suffices

Together with a curvature condition on the same step, Armijo guarantees convergence of the line-search method. Alone it still prevents unbounded increase.

To check your understanding, write the inequality, start at one and pair with curvature.

Armijo asks for a fraction of the decrease the gradient predicts.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Armijo constant controls acceptable decrease)

The constant $c$ in the Armijo condition weighs the predicted linear decrease against the actual one; typical values are $10^{-4}$ for Newton and quasi-Newton methods, and $c$ close to 1 forces a nearly exact line search.

## Proof

With $c$ small the bound $f(x)+c\alpha\nabla f^{\mathsf T}d$ is close to $f(x)$, so almost any decrease is accepted; with $c$ near 1 the accepted step must achieve close to the full linear prediction, which for a quadratic means a step near the exact minimiser. The intermediate values balance the cost of extra function evaluations against the quality of the step.

## Worked example

**Step 1.** $f(x)=x^2$ at $x=1$, $d=-2$, $\alpha=0.25$.
**Step 2.** Actual value $f(0.5)=0.25$, decrease $0.75$.
**Step 3.** Predicted decrease $\alpha|\nabla f^{\mathsf T}d|=0.25\cdot4=1$; the ratio is $0.75$.

**Answer.** the step achieves three quarters of the linear prediction, so it passes for any $c<0.75$.

**Check.** With $c=10^{-4}$ the bound is $0.9999$; with $c=0.9$ it is $0.1$, and $0.25$ fails, forcing a smaller step.

### Common mistake

choosing $c=1$ and then wondering why the line search never terminates on a curved function; exact linear decrease is only attained in the limit.
