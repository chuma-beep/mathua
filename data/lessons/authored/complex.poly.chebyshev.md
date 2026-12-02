# Chebyshev polynomials

Chebyshev polynomials satisfy T_n(cos θ)=cos(nθ), which pins their values at 1, -1 and 0.

## Definition

The recurrence \(T_{0}=1\), \(T_{1}=z\), \(T_{n+1}=2zT_{n}-T_{n-1}\) produces a polynomial of degree \(n\).

## Values at 1 and -1

\(T_{n}(1)=1\) and \(T_{n}(-1)=(-1)^{n}\), because the cosine takes those endpoint values.

## Values at zero

\(T_{n}(0)=0\) for odd \(n\), while for even \(n\) it is \((-1)^{n/2}\).

To check your understanding, apply the recurrence, evaluate at one and test odd degree.

The cosine identity converts trigonometric parity into polynomial values.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Chebyshev polynomials and the extremal property)

Define $T_n$ by $T_n(\cos\theta) = \cos(n\theta)$ and extend polynomially. Then $T_0 = 1$, $T_1 = x$ and $T_{n+1} = 2xT_n - T_{n-1}$, the leading coefficient of $T_n$ for $n \ge 1$ is $2^{n-1}$, and among all monic polynomials of degree $n$ the polynomial $2^{1-n}T_n$ has the smallest possible maximum modulus on $[-1,1]$.

## Proof

The recurrence follows from $\cos((n+1)\theta) + \cos((n-1)\theta) = 2\cos\theta\cos(n\theta)$, and induction on it gives the leading coefficient. For the extremal property, $2^{1-n}T_n$ has the $n$ extrema $\pm 2^{1-n}$ at $\theta = k\pi/n$ alternating in sign. If a monic $p$ of degree $n$ had smaller maximum modulus, then $p - 2^{1-n}T_n$ would be a polynomial of degree at most $n-1$ with alternating signs at those $n$ points, hence at least $n$ zeros by the intermediate value theorem, a contradiction.

## Worked example

Compute $T_3$ and evaluate it at $x = 1/2$.

**Step 1.** $T_2 = 2x^2 - 1$ and $T_3 = 2xT_2 - T_1 = 4x^3 - 3x$.

**Step 2.** At $x = 1/2$: $4\cdot\tfrac18 - \tfrac32 = \tfrac12 - \tfrac32 = -1$.

**Step 3.** The trig form predicts $T_3(\cos 60^\circ) = \cos 180^\circ = -1$, which agrees.

**Answer.** $T_3(x) = 4x^3 - 3x$ and $T_3(1/2) = -1$.

**Check.** The roots of $T_3$ are $0$ and $\pm\sqrt3/2$, i.e. $\cos 90^\circ$, $\cos 30^\circ$, $\cos 150^\circ$, matching the formula $\cos\frac{(2k-1)\pi}{6}$.

### Common mistake

Using $T_n(x) = \cos(nx)$. That identity holds only for $x = \cos\theta \in [-1,1]$; outside the interval $T_n$ grows like $2^{n-1}x^n$, and $T_3(2) = 32 - 6 = 26$, not $\cos 6$.
