# Liouville's Theorem

## Bounded entire functions

Liouville's theorem states that a bounded entire function is constant. An entire function is analytic on the whole complex plane, and bounded means that its modulus is at most some fixed number everywhere. The theorem is surprising because real differentiable functions can be bounded and nonconstant, such as sine and cosine.

The proof uses Cauchy's estimate for the first derivative. On a circle of radius r around any point, the derivative is bounded by the maximum modulus on that circle divided by r. Letting r grow makes the bound tend to zero, so the derivative vanishes everywhere. A function with zero derivative on a connected domain is constant.

An equivalent statement is that a nonconstant entire function is unbounded. This form is often easier to apply: if a problem gives a nonconstant entire function and claims a global bound, the claim is false. Polynomials of positive degree, the exponential and sine are all unbounded on the complex plane.

## The proof

The estimate is the heart of the proof. Analyticity gives a power series at each point, and Cauchy's integral formula gives the derivative as an integral over a circle. The modulus of the integral is at most the length of the circle times the maximum of the integrand, which produces the factor of r in the denominator.

Letting the radius tend to infinity is legitimate because the function is entire, so the circle can be chosen as large as we like. The bound on the derivative tends to zero, and since the point was arbitrary, the derivative is identically zero. Connectedness of the plane then forces the function to be constant.

The theorem has a converse in spirit: constants are exactly the bounded entire functions. That classification is the first step in many arguments. For instance, if an entire function misses a value, one can compose with a Möbius map and apply Liouville to prove a stronger result, which leads toward Picard's theorem.

## Polynomial growth

A useful generalization says that if an entire function grows at most like a constant times the n-th power of the modulus, then it is a polynomial of degree at most n. The proof applies Cauchy's estimates to derivatives of order n plus one and lets the radius tend to infinity, forcing those derivatives to vanish.

This polynomial-growth version explains why entire functions with slow growth are so rigid. A bounded entire function is the case n equal to zero. Linear growth forces an affine function, quadratic growth forces a quadratic, and so on. The bound only needs to hold for large modulus, since a finite initial region is compact and can be absorbed into the constant.

When solving problems, identify the growth exponent first. If the hypothesis gives a bound of the form C times modulus to the n, the conclusion is a polynomial of degree at most n. If the function is also known to have degree exactly n, then it must be a polynomial of that degree, and its leading coefficient can often be recovered from a limit.

## Theorem (Liouville)

If $f$ is entire and there is a constant $M$ with $|f(z)| \le M$ for every $z \in \mathbb{C}$, then $f$ is constant.

## Proof

Let $a \in \mathbb{C}$ and $r > 0$. The Cauchy integral formula for the derivative gives
$$f'(a) = \frac{1}{2\pi i}\oint_{|z-a| = r} \frac{f(z)}{(z-a)^2}\,dz,$$
so the ML estimate bounds
$$|f'(a)| \le \frac{1}{2\pi}\cdot 2\pi r \cdot \frac{M}{r^2} = \frac{M}{r}.$$
The bound holds for every $r > 0$. Letting $r \to \infty$ forces $f'(a) = 0$. Since $a$ was arbitrary, $f' \equiv 0$ on the connected set $\mathbb{C}$, so $f$ is constant.

## Worked example

**Step 1.** Test the hypothesis on $f(z) = e^{z}$. It is entire, so the only question is boundedness.

**Step 2.** On the real axis, $f(t) = e^{t}$, and $e^{t} \to \infty$ as $t \to \infty$. So $f$ is unbounded.

**Step 3.** Confirm with a direction on which it is bounded: for $z = iy$, $|e^{iy}| = 1$. A single bounded direction does not make the function bounded.

**Step 4.** Now test $g(z) = \dfrac{1}{1+z^2}$, which is bounded on large circles because $|g| \approx 1/|z|^2$. It is not entire: $g$ has poles at $\pm i$.

**Answer.** Liouville applies to $e^{z}$ only if $e^{z}$ were bounded, which it is not; and $g$ escapes the theorem by failing to be entire, not by being unbounded.

**Check.** The theorem's two hypotheses are independence: boundedness alone (as $g$ shows on a large circle) and entireness alone (as $e^{z}$ shows) are each insufficient.

### Common mistake

Assuming a function that is bounded on every circle but has a pole inside still counts as bounded entire. The pole is exactly the point the hypothesis forbids.
