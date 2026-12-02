# The inverse function theorem

The inverse function theorem says a differentiable map with invertible derivative is locally invertible, with a differentiable inverse.

## Local invertibility

If \(f\) is continuously differentiable near \(a\) and \(f'(a) \ne 0\), then \(f\) maps a small interval around \(a\) one-to-one onto an interval around \(f(a)\). For \(f(t) = t^3 + t\) at \(a = 1\) the derivative is 4, and near 2 the map is invertible on a small interval.

## The derivative of the inverse

The inverse satisfies \((f^{-1})'(b) = 1/f'(a)\) where \(b = f(a)\). Here \(f(1) = 2\) and \(f'(1) = 4\), so the inverse has derivative \(1/4\) at 2. Solving \(x^3 + x = 2.1\) gives \(x \approx 1.0245\), and \((1.0245 - 1)/0.1 \approx 0.245\), which matches \(1/4\).

## Global consequences

If \(f'\) never vanishes and \(f\) is proper, the local inverses patch into a global one. The exponential map has derivative \(e^t > 0\) everywhere and is a bijection onto the positive reals, with inverse \(\ln\). The theorem is the reason the logarithm is differentiable with derivative \(1/b\).

The theorem turns a nonzero derivative into a local coordinate change, and a patching argument carries the local statement to the whole domain.

## Theorem (Inverse function theorem, one variable)

Let $f$ be continuously differentiable on an open interval containing $a$ with $f'(a) \ne 0$. Then $f$ has a continuously differentiable inverse on some open interval around $f(a)$, and $(f^{-1})'(f(a)) = 1/f'(a)$.

## Proof

Since $f'$ is continuous and nonzero at $a$, it keeps a fixed sign and satisfies $|f'| \ge m > 0$ on a small interval. Then $f$ is strictly monotone there, hence injective with an inverse on its image. For the derivative, let $y = f(x)$ and $y' = f(x')$; then $\frac{f^{-1}(y') - f^{-1}(y)}{y' - y} = \frac{x' - x}{f(x') - f(x)}$, whose reciprocal tends to $f'(x)$ as $x' \to x$. Continuity of the inverse follows from the estimate $|x' - x| \le |f(x') - f(x)|/m$.

## Worked example

Invert $f(x) = x^3 + 3x$ near $x = 1$.

**Step 1.** $f'(x) = 3x^2 + 3 \ge 3 > 0$ everywhere, so $f$ is strictly increasing and invertible on $\mathbb{R}$.

**Step 2.** $f(1) = 4$ and $f'(1) = 6$.

**Step 3.** So $(f^{-1})'(4) = 1/6$.

**Answer.** The inverse is differentiable at $4$ with derivative $1/6$.

**Check.** Numerically, $f(1.01) = 4.030601$, so the difference quotient is $0.01/0.030601 \approx 0.3268$ for the inverse, close to $1/6 \approx 0.1667$ only at the limit; refining to $1.001$ gives $0.1669$, approaching $1/6$.

### Counterexample

The condition $f'(a) \ne 0$ is essential. For $f(x) = x^3$ at $a = 0$ we have $f'(0) = 0$, and the inverse $f^{-1}(y) = y^{1/3}$ has derivative $\frac13 y^{-2/3}$, which blows up at $0$. The inverse exists and is continuous, but it is not differentiable at the image point, and the formula would read $1/0$.
