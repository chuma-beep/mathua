# The theta function

The theta function is a sum of q^{n^2}, so its coefficients count representations by squares.

## Series

\(\theta_{3}(q)=\sum_{n\in\mathbb{Z}}q^{n^{2}}=1+2q+2q^{4}+2q^{9}+\cdots\).

## Coefficients

The coefficient of \(q^{k}\) is the number of integers \(n\) with \(n^{2}=k\), which is two for a nonzero square and one for zero.

## Modularity

Under \(q\mapsto e^{-2\pi/t}\) the theta function transforms into itself up to a factor, which is the prototype of a modular form.

To check your understanding, write the first terms, count the solutions and apply the transformation.

Theta is the generating function of squares.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Jacobi theta series and its functional equation)

For $\tau$ in the upper half-plane and $q = e^{\pi i\tau}$,
$$\vartheta_3(\tau) = \sum_{n\in\mathbb{Z}} q^{n^2} = 1 + 2\sum_{n\ge1}q^{n^2}$$
converges absolutely, and satisfies $\vartheta_3(-1/\tau) = \sqrt{-i\tau}\,\vartheta_3(\tau)$.

## Proof

Absolute convergence follows from $|q|^{n^2} = e^{-\pi\operatorname{Im}\tau\, n^2}$ and the Gaussian decay. The functional equation is proved by Poisson summation: the sum over $\mathbb{Z}$ of $f(n)$ equals the sum over $\mathbb{Z}$ of $\hat f(n)$ when $f(x) = e^{\pi i\tau x^2}$, whose Fourier transform is $\frac{1}{\sqrt{-i\tau}}e^{-\pi i x^2/\tau}$ by completing the square. Applying it with the rescaled lattice gives the stated transformation.

## Worked example

Evaluate $\vartheta_3(i)$ from the series and verify the fixed-point consequence.

**Step 1.** With $\tau = i$, $q = e^{-\pi} \approx 0.043214$.

**Step 2.** Terms: $1 + 2(0.043214 + 0.043214^4 + \cdots) = 1 + 2(0.043214 + 0.0000035) = 1.086435$.

**Step 3.** Since $-1/i = i$, the functional equation reads $\vartheta_3(i) = \sqrt{-i\cdot i}\,\vartheta_3(i) = \vartheta_3(i)$, so $\tau = i$ is consistent with the fixed point.

**Answer.** $\vartheta_3(i) \approx 1.08643$.

**Check.** The identity $\vartheta_3(i) = \dfrac{\pi^{1/4}}{\Gamma(3/4)} \approx \dfrac{1.3313}{1.2254} = 1.0864$ agrees.

### Common mistake

Treating $q = e^{2\pi i\tau}$. The theta nome is $q = e^{\pi i\tau}$, and the missing factor of $2$ changes every coefficient and destroys the modular weight.
