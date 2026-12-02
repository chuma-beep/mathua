# Backward differentiation formulas

Backward differentiation formulas fit a polynomial through past values and impose the derivative at the new time. The family is implicit and includes methods that remain stable on stiff problems.

## Construction

A polynomial is interpolated through the new value and several past values. Its derivative at the new time is set equal to the right-hand side, which produces one implicit equation per step.

## First and second order

The first-order formula is backward Euler. The second-order formula uses the last three values and is still A-stable, which is why it is the workhorse of stiff solvers.

## Stability limits

Higher-order formulas lose A-stability, and the family is zero-stable only up to order six. Beyond that order the method is unstable in principle, so a practical solver stops at five.

To check your understanding, interpolate the past values, identify BDF1 and state the order bound.

BDF trades the large stability region of one-step methods for higher order at the cost of a history of past values.

## Theorem (BDF methods and their stability)

The $k$-step backward differentiation formula has order $k$ and is zero-stable for $k\le6$; only $k=1,2$ are A-stable, and for $k\ge3$ the methods are $A(\alpha)$-stable with angle decreasing in $k$. For $k=2$,
$$y_{n+1}=\tfrac43y_n-\tfrac13y_{n-1}+\tfrac23hf(t_{n+1},y_{n+1}).$$

## Proof

Differentiate the interpolating polynomial through the $k+1$ most recent values at $t_{n+1}$; the resulting linear functional annihilates polynomials of degree $k$, giving order $k$, and the error constant is the corresponding $k$-th divided difference. Zero-stability is read off the characteristic polynomial $\rho(\zeta)=\sum_{j=0}^{k}\alpha_j\zeta^{k-j}$, whose roots are simple and on or inside the unit circle exactly up to $k=6$; the A-stability restriction is the Dahlquist barrier applied to the implicit family.

## Worked example

$y'=-5y$, $y(0)=1$, $h=0.1$, BDF2 from exact $y_1=e^{-0.5}=0.60653$.

**Step 1.** $\tfrac43(0.60653)-\tfrac13(1)=0.80871-0.33333=0.47538$.

**Step 2.** The implicit term: $y_2=0.47538+\tfrac{2}{3}(0.1)(-5y_2)=0.47538-0.33333y_2$.

**Step 3.** So $1.33333y_2=0.47538$ and $y_2=0.35653$; exact $e^{-1}=0.36788$, error $0.011$.

**Answer.** $y_2=0.35653$.

**Check.** The amplification factor $R(z)$ at $z=-0.5$ has modulus below 1, and the relative error $3\%$ is typical for $h\lambda$ of this size.

### Common mistake

Using BDF6 for accuracy while ignoring its narrow stability angle: for problems with eigenvalues near the imaginary axis the method is unstable even though it is formally high order.
