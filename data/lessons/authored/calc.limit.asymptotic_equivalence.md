# Asymptotic equivalence

Two functions are asymptotically equivalent when their ratio tends to 1. The leading term controls the growth and the lower-order terms disappear from the ratio.

## The ratio limit

Write f and g and form the quotient f over g. If the quotient tends to 1, the functions are asymptotically equivalent. The lower-order terms cancel in the ratio even when they are present in both functions.

## Leading coefficients

When f and g have the same leading power, the ratio limit is the ratio of the leading coefficients. A coefficient ratio of 1 gives asymptotic equivalence. Any other ratio gives a constant different from 1.

## Comparing growth rates

A higher power in the numerator makes the ratio diverge. A higher power in the denominator makes it tend to zero. In neither case are the functions asymptotically equivalent.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

A complete answer states the governing relation, substitutes the given values and reports the result with the correct sign and units.

## Theorem (Equivalent infinitesimals)

Write \(f \sim g\) as \(x \to a\) when \(f(x)/g(x) \to 1\). If \(f \sim g\) and \(h \sim k\) then \(fh \sim gk\) and \(f/h \sim g/k\) wherever the quotients are defined. Consequently, if \(\lim g(x)h(x) = L\) then \(\lim f(x)h(x) = L\) as well, because
\[
\frac{f(x)h(x)}{g(x)h(x)} = \frac{f(x)}{g(x)} \to 1 .
\]

## Proof

The product rule is immediate from the definition:
\[
\frac{f(x)h(x)}{g(x)k(x)} = \frac{f(x)}{g(x)} \cdot \frac{h(x)}{k(x)} \to 1 \cdot 1 = 1 .
\]
For the consequence, write \(f h = (f/g)\, g h\). The first factor tends to \(1\), the product \(g h\) tends to \(L\), so the algebra of limits gives \(f h \to L\). The same argument with \(k\) in place of \(h\) handles a quotient of two equivalences. The relation is symmetric and transitive but not compatible with addition: \(x \sim x + x^{2}\) near \(0\), yet \(x - x = 0\) is not equivalent to \((x + x^{2}) - x = x^{2}\).

## Worked example

Find
\[
\lim_{x \to 0} \frac{1 - \cos x}{x^{2}} .
\]
Use \(1 - \cos x = 2 \sin^{2}(x/2)\). Since \(\sin u \sim u\) as \(u \to 0\), the numerator is equivalent to \(2 (x/2)^{2} = x^{2}/2\). Therefore
\[
\frac{1 - \cos x}{x^{2}} \sim \frac{x^{2}/2}{x^{2}} = \frac{1}{2},
\]
so the limit is \(1/2\).

**Answer.** \(1/2\).

**Check.** At \(x = 0.1\) the quotient is \((1 - 0.995004\ldots)/0.01 = 0.49958\ldots\), close to \(0.5\), and at \(x = 0.01\) it is \(0.4999958\ldots\).

### Common mistake

Replacing a factor by an equivalent one inside a sum or difference is invalid. From \(\sin x \sim x\) one might write \((x - \sin x)/x^{3} \sim (x - x)/x^{3} = 0\), but the true limit is \(1/6\). Equivalence controls ratios, not differences.
