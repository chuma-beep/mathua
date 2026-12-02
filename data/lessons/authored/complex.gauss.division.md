# Division in the Gaussian integers

Gaussian division rounds the real and imaginary parts of a quotient to the nearest integers. The remainder is smaller than the divisor in norm.

## Rounding the quotient

Divide \(z\) by \(w\) in the complex numbers, then round both coordinates to the nearest integer to obtain the Gaussian quotient.

## The remainder bound

The remainder \(r=z-qw\) satisfies \(N(r)\le N(w)/2\), which is the analogue of a remainder smaller than the divisor.

## Euclidean algorithm

Replacing the pair by the divisor and the remainder decreases the norm, so the process terminates at a greatest common divisor.

To check your understanding, round a real quotient, square the remainder and take one Euclidean step.

Rounding the quotient makes the Gaussian integers a Euclidean domain.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Divide $z = 7 + 3i$ by $w = 2 + i$ with remainder in $\mathbb{Z}[i]$.

**Step 1.** $\frac{z}{w} = \frac{(7 + 3i)(2 - i)}{5} = \frac{17 - i}{5} = 3.4 - 0.2i$.

**Step 2.** Round each coordinate to the nearest integer: $q = 3$.

**Step 3.** $r = z - qw = 7 + 3i - 6 - 3i = 1$, so $N(r) = 1 < 5 = N(w)$.

**Answer.** $7 + 3i = 3(2 + i) + 1$ with $N(1) < N(2+i)$.

**Check.** $3(2 + i) + 1 = 7 + 3i$, and $1 < 5$ confirms the remainder is smaller in norm.

## Derivation

Division in $\mathbb{Z}[i]$ proceeds by dividing in $\mathbb{Q}(i)$ and rounding the real and imaginary parts to the nearest integers. The remainder satisfies $N(r) = N(w)\cdot N(z/w - q) \le N(w)(1/4 + 1/4) = N(w)/2$, which is strictly less than $N(w)$ whenever $w \ne 0$. Rounding ties arbitrarily does not affect the bound, only which remainder is chosen, and this is the step that makes the Euclidean algorithm terminate.
