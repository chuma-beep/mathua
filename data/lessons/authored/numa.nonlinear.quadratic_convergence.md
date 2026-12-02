# Quadratic convergence

An iteration converges quadratically when the error at the next step is proportional to the square of the current error. The number of correct digits doubles each step.

## The definition

\(e_{k+1}\le Ce_k^{2}\) near the limit. The constant \(C\) depends on the second derivative and on the conditioning of the Jacobian.

## Digit count

If the error starts at \(10^{-1}\) and \(C\) is about one, the sequence is \(10^{-1},10^{-2},10^{-4},10^{-8}\), so six steps reach machine precision.

## Failure modes

A multiple root drops the order to linear. An inaccurate Jacobian also destroys the quadratic term and leaves superlinear convergence at best.

To check your understanding, write the error bound, double the digits and recognise a multiple root.

Doubling digits per step is the signature of a correct Newton iteration.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (quadratic convergence squares the error)

If $\|e_{k+1}\|\le C\|e_k\|^2$ then after $k$ steps the error is roughly $C^{-1}(C\|e_0\|)^{2^k}$, so the number of correct digits doubles each iteration; the number of steps to reach tolerance $\tau$ from $e_0$ is about $\log_2\log(\tau^{-1})$.

## Proof

Iterating the inequality gives $\|e_k\|\le C^{-1}(C\|e_0\|)^{2^k}$ by induction: if the bound holds at step $k$, then $\|e_{k+1}\|\le C(C^{-1})^2(C\|e_0\|)^{2^{k+1}}=C^{-1}(C\|e_0\|)^{2^{k+1}}$. Taking logarithms twice turns the requirement into a linear condition on $k$, giving the logarithmic-in-logarithm estimate.

## Worked example

**Step 1.** $e_0=0.1$ with $C=1$.
**Step 2.** Then $e_1=0.01$, $e_2=10^{-4}$, $e_3=10^{-8}$.
**Step 3.** To reach $10^{-16}$ takes four more squarings, that is four steps.

**Answer.** errors $0.1$, $0.01$, $10^{-4}$, $10^{-8}$, $10^{-16}$: four steps from $0.1$ to machine precision.

**Check.** The digit count doubles: 1, 2, 4, 8, 16, which is what squaring the error means.

### Common mistake

expecting quadratic convergence far from the root; outside the neighbourhood of $x^*$ Newton can diverge or cycle.
