# Euler integrals of the first kind

The beta function is a ratio of gamma values, and at positive integers it is a ratio of factorials.

## Definition

\(B(p,q)=\Gamma(p)\Gamma(q)/\Gamma(p+q)\) for positive real parts.

## Integer values

\(B(m,n)=\frac{(m-1)!(n-1)!}{(m+n-1)!}\), a rational number with an integer denominator.

## Symmetry

\(B(p,q)=B(q,p)\), visible from the definition and from the integral representation.

To check your understanding, write the gamma ratio, build the factorial ratio and swap the arguments.

The beta function packages a ratio of factorials as a single symbol.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Beta–Gamma relation)

For $\operatorname{Re}p, \operatorname{Re}q > 0$,
$$B(p,q) = \int_0^1 t^{p-1}(1-t)^{q-1}dt = \frac{\Gamma(p)\Gamma(q)}{\Gamma(p+q)}.$$

## Proof

Start from $\Gamma(p)\Gamma(q) = \int_0^\infty\!\!\int_0^\infty u^{p-1}v^{q-1}e^{-(u+v)}du\,dv$ and substitute $u = st$, $v = s(1-t)$ with Jacobian $s$. The double integral becomes
$$\int_0^\infty s^{p+q-1}e^{-s}ds \cdot \int_0^1 t^{p-1}(1-t)^{q-1}dt = \Gamma(p+q)\,B(p,q).$$

## Worked example

Compute $B(3,2)$ two ways.

**Step 1.** By the integral: $\int_0^1 t^2(1-t)dt = \int_0^1 (t^2 - t^3)dt = \tfrac13 - \tfrac14 = \tfrac1{12}$.

**Step 2.** By Gamma: $\dfrac{\Gamma(3)\Gamma(2)}{\Gamma(5)} = \dfrac{2!\cdot1!}{4!} = \dfrac{2}{24} = \dfrac1{12}$.

**Answer.** $1/12$.

**Check.** $B(p,q) = B(q,p)$: $B(2,3) = \int_0^1 t(1-t)^2dt = \tfrac12 - \tfrac23 + \tfrac14 = \tfrac1{12}$, the same.

### Common mistake

Forgetting the normalising $\Gamma(p+q)$. The raw product $\Gamma(p)\Gamma(q)$ is not the Beta integral; for $p=3,q=2$ that product is $2$, six times too large.
