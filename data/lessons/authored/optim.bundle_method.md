# Bundle methods

A bundle method keeps a collection of subgradients and builds a cutting-plane model. A trust region keeps the model honest.

## The cutting model

Each evaluated point contributes a linear piece below the function. The maximum of those pieces is a lower bound that improves as the bundle grows.

## The trust region

The model is trusted only near the current point. A radius limits the step, and the ratio of actual to predicted decrease updates it.

## The master

The master minimises the model over the trust region. Its solution proposes the next evaluation point.

To check your understanding, evaluate each linear piece, count the stored subgradients and minimise the model with the radius.

The bundle method is a cutting-plane method with a stability term. The term prevents the wild steps that a pure cutting plane can take.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(f(x) = \max(x - 1,\ -x - 1,\ 0)\). The minimiser is \(x = 0\) with value \(0\), but a bundle method starts with one piece.

**Step 1.** At \(x_0 = 2\) the active piece is \(x - 1\), so the model is \(m_0(x) = x - 1\) with \(f(2) = 1\).

**Step 2.** Minimising the model alone is unbounded below, so the bundle method minimises \(m_0(x) + \tfrac{1}{2t}(x - 2)^2\) with \(t = 1\), giving \(x = 1\).

**Step 3.** Evaluate the true function at \(x = 1\): the maximum of \(0\), \(-2\) and \(0\) is \(0\). Add that piece, so \(m_1(x) = \max(x-1, 0)\) plus the already known \(-x-1\).

**Step 4.** The model plus quadratic term now has its minimum where the two kinks balance, at \(x = 0\), where \(f(0) = 0\).

**Answer.** \(x = 0\) after two iterations, with value \(0\).

**Check.** At \(x = 0\) the subdifferential of the maximum contains \(0\), since the pieces \(x-1\) and \(-x-1\) have slopes \(+1\) and \(-1\) and both are active.

## Derivation

A bundle method keeps a set of linearisations \(f(x_i) + g_i^\top(x - x_i)\) and uses their maximum as a model. A pure cutting plane can be unbounded below and can zigzag, so the model is stabilised either by a proximal term, giving the quadratic subproblem above, or by a trust region on \(\|x - x_k\|\). Each solve returns a candidate whose true value is evaluated, adding one cut per iteration. When the predicted decrease and the actual decrease agree, the step is accepted and the centre moves; otherwise the model is trusted less. Convergence follows because the model underestimates \(f\) and the stabiliser makes each subproblem well posed, so the sequence of centres has a subsequence converging to a minimiser.

### Common mistake

Accepting every candidate step. A step that improves the model may worsen the true function, and accepting it can destroy the bundle's accumulated information; the predicted-versus-actual test is what makes the method robust.
