# Continuity of inverse functions

A continuous strictly monotone function has a continuous inverse on its range.

## Inverse functions

An inverse reverses the input and output. Its graph is the reflection of the original graph across the line y equals x. A point on the original graph gives a point on the inverse graph.

## Continuity

A continuous strictly monotone function has a continuous inverse. The monotonicity prevents jumps in the inverse. The inverse is evaluated on the range of the original function.

## Monotonicity

Strict monotonicity on an interval is the key hypothesis. A function that changes direction can fail to have an inverse. The inverse of a strictly increasing continuous function is also strictly increasing.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Continuity of an inverse function)

Let \(f\) be continuous and strictly monotone on an interval \(I\). Then \(f\) is injective, \(f(I)\) is an interval, and the inverse \(f^{-1} \colon f(I) \to I\) is continuous. Strict monotonicity is what makes the inverse single-valued; continuity of \(f\) is what makes its range an interval with no gaps.

## Proof

Suppose \(f\) is strictly increasing, the decreasing case being similar. Fix \(y_{0} = f(x_{0})\) in \(f(I)\) and let \(y_{n} \to y_{0}\) with \(y_{n} \in f(I)\). Write \(x_{n} = f^{-1}(y_{n})\). The sequence \((x_{n})\) is bounded: choose \(u < x_{0} < v\) in \(I\), then eventually \(f(u) < y_{n} < f(v)\), so eventually \(u < x_{n} < v\). If a subsequence \(x_{n_{k}}\) converged to some \(x\), continuity of \(f\) would give \(f(x) = \lim y_{n_{k}} = y_{0}\), hence \(x = x_{0}\) by injectivity. Every convergent subsequence has the same limit \(x_{0}\), and a bounded sequence all of whose convergent subsequences share one limit converges to it. Therefore \(f^{-1}(y_{n}) \to f^{-1}(y_{0})\), which is continuity at \(y_{0}\).

## Worked example

The function \(f(x) = x^{2}\) is continuous and strictly increasing on \([0,2]\), with range \([0,4]\). Its inverse is \(f^{-1}(y) = \sqrt{y}\). Continuity of the inverse at \(y = 0\) is one-sided: for \(y \ge 0\), \(\sqrt{y} \to 0\) as \(y \to 0^{+}\). At an interior point such as \(y = 1\), the inverse is continuous from both sides, and \(\sqrt{1.01} = 1.004987\ldots\) stays close to \(1\).

**Answer.** \(f^{-1}(y) = \sqrt{y}\) is continuous on \([0,4]\), with one-sided continuity at the endpoint \(0\).

**Check.** The inverse maps \(y = 0.99\) to \(0.994987\ldots\) and \(y = 1.01\) to \(1.004987\ldots\); both are within \(0.005\) of \(1\) when \(y\) is within \(0.01\) of \(1\).

### Common mistake

Continuity of \(f\) alone does not give a continuous inverse, because it does not give an inverse at all. The function \(x^{2}\) on \([-1,1]\) is continuous but not injective, and \(\sin x\) on \([0,\pi]\) is continuous and has an inverse only after restricting the domain to an interval of strict monotonicity.
