# Removable discontinuities and continuous extensions

A removable discontinuity has a finite limit that differs from the function value or is not assigned. The continuous extension fills the hole with that limit.

## Removable discontinuity

Factor and cancel the common factor. The simplified expression gives the limit at the missing point. The original function may be undefined there.

## The extension

Define the function at the missing point to equal the limit. The new function is continuous at that point. The extension changes only the single point.

## Classification

A finite limit with a missing or different value is removable. A jump or an infinite limit is not removable. The classification depends on the one-sided limits.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Removable discontinuities)

Suppose \(f\) is defined on a punctured neighbourhood of \(a\) and \(L = \lim_{x \to a} f(x)\) exists. Then \(f\) has a unique continuous extension to \(a\), namely
\[
F(x) = f(x) \text{ for } x \neq a, \qquad F(a) = L .
\]
In particular, if \(f(a)\) was undefined or differed from \(L\), the discontinuity at \(a\) is removable.

## Proof

Continuity of \(F\) at \(a\) requires \(\lim_{x \to a} F(x) = F(a)\). Since \(F\) agrees with \(f\) off \(a\), the left side is \(L\), and the definition sets \(F(a) = L\), so the requirement holds. Uniqueness follows because any continuous extension \(G\) must satisfy \(G(a) = \lim_{x \to a} G(x) = \lim_{x \to a} f(x) = L\).

## Worked example

The function
\[
f(x) = \frac{x^{2} - 9}{x - 3}
\]
is undefined at \(3\). For \(x \neq 3\), \(f(x) = x + 3\), so \(\lim_{x \to 3} f(x) = 6\). The continuous extension is \(F(3) = 6\), and then \(F(x) = x + 3\) on all of \(\mathbb{R}\).

**Answer.** \(F(3) = 6\).

**Check.** Values near \(3\) confirm the limit: \(f(2.99) = 5.99\) and \(f(3.01) = 6.01\). The extension fills a single point, not a gap in the graph.

### Common mistake

A removable discontinuity is not a jump. The function \(g(x) = |x|/x\) has one-sided limits \(-1\) and \(1\) at \(0\), so no single value at \(0\) makes it continuous; that discontinuity is a jump, not removable. Simplifying a formula also does not make the original function continuous at the excluded point.
