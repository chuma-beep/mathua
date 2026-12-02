# Choosing a smoothing parameter

The smoothing parameter sets both the accuracy and the conditioning. A schedule is often better than one fixed value.

## The accuracy trade

A small parameter keeps the solution accurate but makes the gradient change quickly. A large parameter conditions the problem and blurs the answer.

## Choosing one value

A fixed value must balance the two errors. The best fixed choice often scales with the square root of the target accuracy.

## The schedule

A decreasing schedule starts smooth and sharpens over time. It reaches high accuracy without paying the conditioning cost from the first iteration.

To check your understanding, multiply the parameter by the Lipschitz constant, estimate the conditioning and halve the parameter.

The error from smoothing is linear in the parameter, while the iteration cost grows as its inverse. The balance is what a schedule exploits.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

A smoothed dual has accuracy \(\mu \log 2\) and smoothness constant \(1/\mu\). A first-order method on a smooth convex function needs \(O(\sqrt{L/\varepsilon})\) iterations for accuracy \(\varepsilon\).

**Step 1.** Choose \(\varepsilon = 0.01\). The smoothing error alone must be below it, so \(\mu \log 2 \le 0.01\), giving \(\mu \le 0.0144\).

**Step 2.** Take \(\mu = 0.01\). Then \(L = 100\) and the outer iteration count scales as \(\sqrt{100/0.01} = 100\).

**Step 3.** A smaller \(\mu = 0.001\) gives smoothing error \(0.0007\) but \(L = 1000\) and about \(316\) iterations: more accuracy, three times the work.

**Answer.** With a budget of about \(100\) iterations, \(\mu = 0.01\) is the balanced choice.

**Check.** The two error sources are \(0.0069\) from smoothing and roughly \(\sqrt{L/\varepsilon}\) inner accuracy; the second exceeds the first at this \(\mu\), so reducing \(\mu\) further buys nothing in total error.

## Derivation

The total error of a smoothed solve is the smoothing bias plus the optimisation error. For the log-sum-exp smoothing of an \(m\)-term maximum the bias is at most \(\mu \log m\), and the smoothness is \(L/\mu\) where \(L\) is the Lipschitz constant of the component functions. Minimising \(\mu \log m + C\sqrt{\mu L / N}\) over \(\mu\) for a fixed iteration budget \(N\) gives \(\mu \asymp N^{-2/3}\), with total error \(O(N^{-2/3})\). This is the standard accuracy limit of smoothing: better than the \(O(N^{-1/2})\) of a subgradient method, worse than the \(O(N^{-2})\) of a method that handles the non-smoothness exactly, such as a bundle method.

### Common mistake

Setting \(\mu\) to machine precision in the hope of exactness. The bias vanishes but the Hessian condition number grows like \(1/\mu^2\), and the inner solver loses all its progress to rounding long before the bias matters.
