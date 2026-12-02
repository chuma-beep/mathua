# The Ito formula

The Ito formula is the chain rule for stochastic integrals. A second-derivative term appears because quadratic variation does not vanish.

## Statement

For \(f\) twice differentiable, \(df(B_t)=f'(B_t)dB_t+\tfrac12 f''(B_t)dt\). The extra term is the Ito correction.

## The correction

The correction integrates the second derivative against the quadratic variation. It is what keeps \(B_t^2-t\) a martingale.

## Worked check

Taking \(f(x)=x^2\) gives \(d(B_t^2)=2B_t dB_t+dt\), so \(B_t^2-t\) has zero drift.

To check your understanding, write the first derivative term, integrate against time and apply f(x)=x squared.

The Ito formula is the chain rule with a drift correction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Ito's formula)

Let \(X_t=X_0+\int_0^tb_s\,ds+\int_0^t\sigma_s\,dB_s\) and let \(f(t,x)\) be twice continuously differentiable in \(x\) and once in \(t\). Then
\[
df(t,X_t)=\Big(\partial_tf+b_t\partial_xf+\tfrac12\sigma_t^2\partial_{xx}f\Big)dt+\sigma_t\partial_xf\,dB_t,
\]
with all derivatives evaluated at \((t,X_t)\). The extra \(\tfrac12\sigma^2\partial_{xx}f\) term is the Ito correction; it is absent from the ordinary chain rule.

## Proof

Expand \(f\) in a Taylor series around \((t,X_t)\) over a small increment:
\[
\Delta f=\partial_tf\,\Delta t+\partial_xf\,\Delta X+\tfrac12\partial_{xx}f\,(\Delta X)^2+\text{higher order terms}.
\]
Now \(\Delta X=b\,\Delta t+\sigma\,\Delta B\), so
\[
(\Delta X)^2=b^2(\Delta t)^2+2b\sigma\,\Delta t\,\Delta B+\sigma^2(\Delta B)^2 .
\]
Summing over a partition and letting the mesh shrink, the terms of order \((\Delta t)^2\) and \(\Delta t\,\Delta B\) vanish, while \(\sum(\Delta B)^2\to t\) in probability by the quadratic variation of Brownian motion. Thus the second-order term contributes \(\tfrac12\sigma^2\partial_{xx}f\,dt\), and the first-order term contributes \(b\partial_xf\,dt+\sigma\partial_xf\,dB\). Collecting the \(dt\) and \(dB\) parts gives the formula.

### Common mistake

The Ito correction cannot be dropped when the integrand depends on \(X\). Applying the ordinary chain rule to \(f(x)=x^2\) would give \(d(B_t^2)=2B_t\,dB_t\), but the correct identity is \(d(B_t^2)=2B_t\,dB_t+dt\). The missing \(dt\) changes every moment computed from the process.
