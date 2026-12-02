# L'Hopital's Rule

**L'Hopital's rule:** for a quotient whose numerator and denominator both tend to zero or both to infinity, the limit of the quotient equals the limit of the quotient of derivatives, when that limit exists.

## The indeterminate case

When a quotient has numerator and denominator both tending to zero, the ratio is not determined by the two limits alone and is called an indeterminate form. L'Hopital's rule replaces the ratio of the functions by the ratio of their derivatives near the point, because the derivatives control how fast each side approaches zero. If the new ratio has a limit, that limit is the limit of the original quotient. The rule applies to the form infinity over infinity as well, by the same comparison of rates.

## Repeated application

When the ratio of the derivatives is again indeterminate, the rule may be applied again, as long as the functions stay differentiable and the new ratio has a limit. Applying it twice is what settles the limit of one minus the cosine over the square, because one application still leaves zero over zero and the second leaves a finite ratio. Each application must itself meet the hypotheses; applying the rule blindly when the ratio of derivatives has no limit proves nothing, even if the original limit exists.

## When it does not help

L'Hopital's rule is a sufficient tool, not a necessary one: the ratio of derivatives may have no limit while the original quotient does, and then the rule is silent. It also gives the wrong answer if the hypotheses are ignored, notably when the denominator has zeros accumulating at the point so that the derivative quotient oscillates. The safe practice is to confirm that the limit of the derivative ratio exists before quoting the rule, and to fall back on the Taylor expansion or a direct estimate when it does not.

## Theorem (L'Hôpital's rule, $0/0$ form)

Let $f, g$ be differentiable on a punctured neighbourhood of $a$ with $f(x), g(x) \to 0$ as $x \to a$, $g'(x) \ne 0$ nearby, and $f'/g' \to L$. Then $f/g \to L$.

## Proof

Extend $f$ and $g$ by $f(a) = g(a) = 0$, which preserves continuity. By the generalised mean value theorem, for $x$ near $a$ there is $\xi$ between $a$ and $x$ with $\frac{f(x)}{g(x)} = \frac{f(x) - f(a)}{g(x) - g(a)} = \frac{f'(\xi)}{g'(\xi)}$. As $x \to a$ the point $\xi \to a$, so the quotient tends to $L$.

## Worked example

Compute $\lim_{x \to 0}\frac{\sin x}{x}$.

**Step 1.** Both numerator and denominator tend to $0$.

**Step 2.** The derivatives are $\cos x$ and $1$, with quotient $\cos x \to 1$.

**Step 3.** L'Hôpital gives the limit $1$.

**Answer.** $\lim_{x\to0}\frac{\sin x}{x} = 1$.

**Check.** The Taylor expansion $\sin x = x - x^3/6 + \cdots$ gives the ratio $1 - x^2/6 + \cdots$, consistent with the limit $1$.

### Counterexample

The converse fails: the quotient of derivatives may have no limit while the original does. Take $f(x) = x^2\sin(1/x)$ and $g(x) = x$ near $0$, with $f(0) = g(0) = 0$. Then $f/g = x\sin(1/x) \to 0$, but $f'(x) = 2x\sin(1/x) - \cos(1/x)$ oscillates without a limit, so $f'/g'$ does not converge. L'Hôpital's rule is one-directional and cannot be used to prove non-existence.
