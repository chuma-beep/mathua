# Continuity of composite functions

A composition of continuous functions is continuous wherever the inner function lands in the domain of the outer function.

## Composition of continuous functions

If g is continuous at a and f is continuous at g of a, then f of g is continuous at a. The limit of the composition is the composition of the limits. The inner value must lie in the outer domain.

## The limit

Compute the inner limit first. If the inner limit is in the domain of the outer function, substitute it. A discontinuity in the outer function can break the conclusion.

## Domain conditions

The composition is undefined when the inner value is outside the outer domain. Continuity cannot repair an undefined value. State the domain before applying the theorem.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (Continuity of a composition)

If \(g\) is continuous at \(a\) and \(f\) is continuous at \(g(a)\), then \(f \circ g\) is continuous at \(a\). Equivalently,
\[
\lim_{x \to a} f(g(x)) = f\!\left(\lim_{x \to a} g(x)\right)
\]
whenever \(f\) is continuous at the inner limit. The inner limit may be infinite only if the statement is interpreted in the extended sense.

## Proof

Let \(\varepsilon > 0\). Continuity of \(f\) at \(b = g(a)\) gives \(\delta_{1} > 0\) such that \(|y - b| < \delta_{1}\) implies \(|f(y) - f(b)| < \varepsilon\). Continuity of \(g\) at \(a\) gives \(\delta > 0\) such that \(|x - a| < \delta\) implies \(|g(x) - b| < \delta_{1}\). Chaining the two implications gives \(|f(g(x)) - f(g(a))| < \varepsilon\) whenever \(|x - a| < \delta\), which is continuity of \(f \circ g\).

## Worked example

Evaluate
\[
\lim_{x \to 0} \cos\!\left(\frac{\sin x}{x}\right).
\]
The inner function \(g(x) = \sin x / x\) is continuous at \(0\) once defined by \(g(0) = 1\), and its limit is \(1\). The cosine is continuous everywhere, so
\[
\lim_{x \to 0} \cos(g(x)) = \cos(1).
\]

**Answer.** \(\cos 1 \approx 0.5403\).

**Check.** At \(x = 0.01\) the inner quotient is \(0.999983\ldots\) and its cosine is \(0.54027\ldots\), close to \(\cos 1 = 0.54030\ldots\).

### Common mistake

The rule needs continuity of the outer function at the inner limit. With \(f(y) = \lfloor y \rfloor\) and \(g(x) = x\), \(\lim g = 0\) but \(\lim \lfloor x \rfloor\) as \(x \to 0\) does not exist, and it is not \(\lfloor 0 \rfloor\) evaluated blindly from one side.
