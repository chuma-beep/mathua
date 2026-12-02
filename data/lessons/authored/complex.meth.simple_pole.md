# Residues from the derivative formula

At a simple pole c the residue is g(c)/h'(c) for f=g/h.

## Formula

If \(f(z)=g(z)/h(z)\) with \(h(c)=0\) and \(h'(c)\ne0\), then \(\operatorname{Res}_{c}f=g(c)/h'(c)\).

## Examples

The residue of \((z+A)/(z-B)\) at \(B\) is \(A+B\), and the residue of \(1/(z-c)\) is one.

## Pole count

A rational function written over distinct linear factors has one simple pole per factor.

To check your understanding, evaluate the numerator, compute a linear residue and factor the denominator.

A simple pole contributes one residue, computed from the numerator and the derivative.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (residue at a simple pole)

Let $f = g/h$ with $g,h$ analytic near $a$, $g(a) \ne 0$, $h(a) = 0$ and $h'(a) \ne 0$. Then
$$\operatorname{Res}(f,a) = \frac{g(a)}{h'(a)}.$$

## Proof

Taylor expand the denominator at $a$: $h(z) = h'(a)(z-a) + O\big((z-a)^2\big)$, and $g(z) = g(a) + O(z-a)$. Hence
$$(z-a)f(z) = \frac{(z-a)g(z)}{h(z)} = \frac{g(a) + O(z-a)}{h'(a) + O(z-a)} \longrightarrow \frac{g(a)}{h'(a)},$$
which is the simple-pole residue by definition.

## Worked example

Find $\operatorname{Res}\!\left(\dfrac{e^z}{z^2+1}, i\right)$.

**Step 1.** $g(z) = e^z$, $h(z) = z^2+1$, and $h(i) = 0$ while $h'(z) = 2z$ gives $h'(i) = 2i \ne 0$.

**Step 2.** $\operatorname{Res} = \dfrac{e^i}{2i} = \dfrac{(\cos 1 + i\sin 1)(-i)}{2} = \dfrac{\sin 1 - i\cos 1}{2}$.

**Step 3.** Numerically $\sin 1 \approx 0.8415$, $\cos 1 \approx 0.5403$, so the residue is $\approx 0.4207 - 0.2702i$.

**Answer.** $\dfrac{\sin 1 - i\cos 1}{2}$.

**Check.** $\lim_{z\to i}(z-i)f(z) = \lim \dfrac{e^z}{z+i} = \dfrac{e^i}{2i}$, the same value.

### Common mistake

Writing $g(a)/h(a)$, which is a division by zero, or forgetting the derivative. For $f = e^z/(z^2+1)$ at $z = i$ the correct denominator factor is $2i$, not $i^2+1 = 0$.
