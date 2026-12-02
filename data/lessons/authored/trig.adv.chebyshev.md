# Chebyshev polynomials of the first kind

Chebyshev polynomials encode the multiple-angle formulas as a recurrence. They turn trigonometric identities into polynomial values and coefficients.

## The recurrence

The first two Chebyshev polynomials are T zero equal to one and T one equal to x. The recurrence T sub n plus one equals two x T sub n minus T sub n minus one generates every later polynomial.

## Values at special points

At x equal to negative one, T sub n is negative one to the n. At x equal to one, every T sub n is one. These values follow directly from the recurrence and provide quick checks.

## The leading coefficient

The leading term of T sub n is two to the n minus one times x to the n. The coefficient doubles at each step. Reading it from the recurrence is faster than expanding the polynomial.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context.

Practice should be answered without a calculator first. Write the relation, substitute the published values and state the integer result. Then check the result against the defining identity or a second representation before moving to the next question.

## Theorem (Chebyshev polynomials of the first kind)

The polynomials defined by $T_n(\cos\theta) = \cos(n\theta)$ satisfy $T_0 = 1$, $T_1(x) = x$ and $T_{n+1} = 2xT_n - T_{n-1}$. They have degree $n$, leading coefficient $2^{n-1}$ for $n \ge 1$, and $n$ simple zeros in $(-1,1)$.

## Proof

The recurrence follows from adding the identities for $\cos((n+1)\theta)$ and $\cos((n-1)\theta)$. The degree and leading coefficient follow by induction from the recurrence. The zeros occur where $\cos(n\theta) = 0$, that is $\theta = (2k+1)\pi/(2n)$, which gives $n$ distinct values of $\cos\theta$ in $(-1,1)$.

## Worked example

Compute $T_3$ and its zeros.

**Step 1.** $T_2 = 2x^2 - 1$ and $T_3 = 2x(2x^2-1) - x = 4x^3 - 3x$.

**Step 2.** The zeros solve $4x^3 - 3x = 0$, giving $x = 0, \pm\sqrt3/2$.

**Step 3.** These match $\cos(\pi/6)$, $\cos(\pi/2)$ and $\cos(5\pi/6)$.

**Answer.** $T_3(x) = 4x^3 - 3x$ with zeros $0, \pm\sqrt3/2$.

**Check.** $T_3(\cos\theta) = 4\cos^3\theta - 3\cos\theta = \cos 3\theta$ by the triple-angle formula, confirming the defining property.

### Counterexample

The identity $T_n(\cos\theta) = \cos n\theta$ holds only for arguments in $[-1,1]$ as real cosines, and extending it blindly outside gives hyperbolic growth. At $x = 2$ the polynomial satisfies $T_3(2) = 32 - 6 = 26$, while $\cos(3\arccos 2)$ involves a complex angle. The polynomial is defined everywhere, but the trigonometric interpretation is local.
