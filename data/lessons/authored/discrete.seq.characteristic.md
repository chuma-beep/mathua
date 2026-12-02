# Characteristic roots

The characteristic roots of a linear recurrence determine its growth. Distinct roots give pure exponentials, while a repeated root of multiplicity \(m\) contributes a polynomial factor of degree \(m-1\).

## Distinct roots

Each root \(r_i\) contributes a term \(A_ir_i^n\). The constants \(A_i\) are fixed by the initial values.

## Repeated roots

A root of multiplicity \(m\) contributes \(n^j r^n\) for \(j=0,\ldots,m-1\). The polynomial factor is what distinguishes the solutions.

## Dominant root

The root of largest modulus controls the asymptotic growth. Ties in modulus produce oscillating or polynomial behaviour.

To check your understanding, form the roots, count multiplicity and compare moduli.

Characteristic roots convert a recurrence into a closed form. The multiplicity bookkeeping is the only subtle part.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the characteristic polynomial of a linear recurrence)

Let $a_n = c_1a_{n-1} + \cdots + c_da_{n-d}$ be a linear recurrence with constant coefficients. A sequence $a_n = r^n$ satisfies it exactly when $r$ is a root of the characteristic polynomial

$$p(r) = r^d - c_1r^{d-1} - \cdots - c_{d-1}r - c_d.$$

## Proof

Substituting $a_n = r^n$ gives $r^n = c_1r^{n-1} + \cdots + c_dr^{n-d}$. Divide by $r^{n-d}$, which is legitimate for $r \ne 0$, and collect: $r^d - c_1r^{d-1} - \cdots - c_d = 0$. Conversely, if $p(r) = 0$ then multiplying the same identity by $r^{n-d}$ returns the recurrence. The case $r = 0$ is excluded because $0^n$ is eventually zero and cannot carry an initial condition; it is handled separately when $0$ is a root.

## Worked example

The Fibonacci recurrence is $a_n = a_{n-1} + a_{n-2}$ with $a_0 = 0$, $a_1 = 1$, so $p(r) = r^2 - r - 1$.

**Step 1.** Solve $r^2 - r - 1 = 0$: $r = \frac{1 \pm \sqrt5}{2}$, so $r_1 = \varphi \approx 1.618034$ and $r_2 = \psi \approx -0.618034$.

**Step 2.** Write $a_n = A\varphi^n + B\psi^n$ and impose the initial conditions: $A + B = 0$ and $A\varphi + B\psi = 1$.

**Step 3.** From $B = -A$, $A(\varphi - \psi) = 1$ with $\varphi - \psi = \sqrt5$, so $A = 1/\sqrt5$ and $B = -1/\sqrt5$.

**Step 4.** Hence $a_n = \frac{\varphi^n - \psi^n}{\sqrt5}$.

**Answer.** $a_{10} = \frac{\varphi^{10} - \psi^{10}}{\sqrt5} = 55$.

**Check.** Evaluate the recurrence directly: $0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55$ gives the same value at $n = 10$.

### Common mistake

Reading the characteristic polynomial off the recurrence with the wrong signs. For $a_n = 3a_{n-1} - 2a_{n-2}$ the polynomial is $r^2 - 3r + 2$, not $r^2 + 3r - 2$; the coefficients move across with the recurrence's own signs reversed.
