# The trapezoidal rule

The trapezoidal rule averages the derivative at both ends of a step. It is second order and A-stable, but it is not L-stable, so it can leave a visible oscillation on a very stiff mode.

## The formula

The new value equals the old value plus half the step times the sum of the old and new derivatives. The new derivative makes the formula implicit, so each step requires a solve.

## Stability function

On the scalar test problem the function is a ratio of two linear factors. Its modulus is at most one on the whole left half-plane, which is the A-stability proof.

## Behaviour at infinity

The ratio tends to minus one rather than zero. A very stiff mode therefore flips sign each step and decays only slowly, which is the ringing that L-stable methods avoid.

To check your understanding, write the average of the two derivatives, apply the test problem and take the limit.

The trapezoidal rule is the standard example of a method that is stable without being sufficiently damped.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the trapezoidal rule is A-stable but not L-stable)

The trapezoidal rule $y_{n+1}=y_n+\tfrac h2\bigl(f_n+f_{n+1}\bigr)$ has order 2, is A-stable, and has $R(z)=(1+z/2)/(1-z/2)$, so $R(z)\to-1$ as $z\to-\infty$.

## Proof

This is the implicit Adams-Moulton one-step method; its order follows from the trapezoid quadrature error $-\tfrac{h^3}{12}y^{(3)}$. For the test equation $(1-\tfrac h2\lambda)y_{n+1}=(1+\tfrac h2\lambda)y_n$, giving $R$; when $\operatorname{Re}z<0$ we have $|1+z/2|<|1-z/2|$, so $|R|<1$. Taking $z\to-\infty$ gives $R\to-1$, so the stiff mode is not annihilated.

## Worked example

$y'=-200(y-\sin t)+\cos t$, exact $\sin t$ plus a fast transient, $h=0.05$, $z=-10$.

**Step 1.** $R=(1-5)/(1+5)=-0.6667$.

**Step 2.** The transient after one step is $-0.667$ of its size, then $0.444$, then $-0.296$: alternating and slowly decaying.

**Step 3.** After ten steps $0.0173$ remains, visible as a sawtooth of that amplitude.

**Answer.** The trapezoidal rule stays bounded but preserves the fast mode as an alternating artefact.

**Check.** $|R|=0.667<1$, confirming A-stability, while $R\not\to0$ confirms the missing L-property.

### Common mistake

Choosing the trapezoidal rule for a stiff problem because it is second order and A-stable. Without L-stability the answer can ring, and users often mistake the ringing for physical oscillation.
