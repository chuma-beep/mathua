# Complex exponentiation

A complex power is defined through the exponential and the logarithm. It can be multivalued when the exponent is not an integer.

## Evaluate a power

Write z to the w as e to the w log z. Use a branch of the logarithm. The result depends on that branch unless w is an integer.

## Apply the principal branch

The principal branch uses the principal logarithm. It gives one distinguished value of the power. Other branches differ by a factor of e to the 2 pi i w.

## Use the exponential identity

The identity e to the a plus b equals e to the a times e to the b holds for complex exponents. It is the fastest way to simplify a product of powers. The identity is not automatically true for arbitrary branches of the logarithm.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (complex powers are multi-valued unless the exponent is integral)

For $z\ne0$ and $\alpha\in\mathbb{C}$ define $z^\alpha=\exp(\alpha\log z)$, using every branch of $\log$. If $\alpha=n\in\mathbb{Z}$ this is the single value $z^n$. Otherwise the values are
$$ z^\alpha=\exp\!\big(\alpha(\ln|z|+i\arg z)\big)\exp(2\pi i k\alpha),\qquad k\in\mathbb{Z}, $$
a set with one value when $\alpha$ is rational with denominator $q$ (exactly $q$ values) and infinitely many values when $\alpha$ is irrational or non-real.

## Proof

The branches of $\log z$ are $\ln|z|+i(\arg z+2\pi k)$. Exponentiating $\alpha$ times this and splitting off the $k=0$ term gives the displayed formula; the factor $e^{2\pi i k\alpha}$ depends only on $k\alpha\bmod 1$. If $\alpha=n$ then $e^{2\pi i k n}=1$ for all $k$. If $\alpha=p/q$ in lowest terms then $e^{2\pi i kp/q}$ takes exactly $q$ distinct values. If $\alpha$ is irrational the multiples $k\alpha$ are distinct mod $1$, giving infinitely many values.

## Worked example

Compute all values of $i^i$.

**Step 1.** $|i|=1$ and $\arg i=\pi/2$, so $\log i=i(\pi/2+2\pi k)$.

**Step 2.** Multiply by $\alpha=i$: $i\log i=i^2(\pi/2+2\pi k)=-(\pi/2+2\pi k)$.

**Step 3.** Exponentiate: $i^i=e^{-\pi/2-2\pi k}$ for $k\in\mathbb{Z}$.

**Answer.** $i^i$ takes the real values $\dots,e^{3\pi/2},e^{-\pi/2},e^{-5\pi/2},\dots$, of which $e^{-\pi/2}\approx0.2079$ is the principal value.

**Check.** The principal value is real and positive, and multiplying by $e^{-2\pi k}$ stays on the positive real axis, so every value is real — surprising but consistent with $i^i=e^{-(\pi/2+2\pi k)}$.

### Common mistake

The familiar power laws fail for non-integral exponents. The rule $(z^a)^b=z^{ab}$ can lose or add branches: taking $z=-1$, $a=2$, $b=1/2$ gives $((-1)^2)^{1/2}=1$, while $z^{ab}=(-1)^{1}=\pm1$ depending on the branch; the two sides coincide only after accounting for all values.
