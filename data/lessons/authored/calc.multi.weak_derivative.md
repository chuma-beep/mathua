# Weak derivatives

A weak derivative moves the derivative onto a test function.

## The integration by parts definition

A function \(v\) is the weak derivative of \(u\) when the integral of \(u\) against a test derivative equals minus the integral of \(v\) against the test function.

The test functions are smooth and vanish near the boundary, so no boundary term appears. Every classical derivative is also a weak derivative. The identity must hold for every test function.

For \(u(x)=x^{2}\) and the test \(\phi=x(1-x)\) both sides equal \(-1/6\).

## An example with a corner

Take \(u(x)=|x|\) on the interval from -1 to 1, which has no derivative at 0.

The weak derivative exists and equals -1 on the left half and 1 on the right half, because the corner cancels the boundary terms. Its square integrates to 2.

The norm in \(H^{1}\) is the square root of \(2/3+2\), about 1.633.

## Sobolev regularity

Each weak derivative in \(L^{2}\) raises the Sobolev order by one.

The function \(|x|\) is in \(H^{1}\) but not in \(H^{2}\), since its derivative jumps. A function with a continuous derivative, such as \(x^{2}\), is in \(H^{2}\) with second weak derivative 2.

The jump is what stops the ascent at a single point.

## Theorem (weak derivatives are unique)

Let $u\in L^1_{\mathrm{loc}}(\Omega)$. If $v\in L^1_{\mathrm{loc}}$ satisfies
$\int_\Omega u\,\partial_i\varphi=-\int_\Omega v\,\varphi$ for every $\varphi\in C_c^\infty(\Omega)$,
then $v$ is determined up to a null set, and it is called the weak derivative $\partial_iu$.

## Proof

Suppose $v$ and $\tilde v$ both qualify. Then $\int_\Omega(v-\tilde v)\varphi=0$ for all test
functions. The fundamental lemma of the calculus of variations says a locally integrable function
orthogonal to every test function is zero almost everywhere: averaging with a mollifier over a
ball contained in $\Omega$ where $v-\tilde v$ has a nonzero integral would produce a test function
with nonzero pairing.

## Worked example

Show that $u(x)=|x|$ on $(-1,1)$ has weak derivative $v(x)=\operatorname{sign}x$.

**Step 1.** Compute $\int_{-1}^{1}|x|\varphi'(x)dx =\int_{-1}^{0}(-x)\varphi'dx+\int_0^{1}x\varphi'dx$.

**Step 2.** Integrate by parts on each half, using that $\varphi$ vanishes at $\pm1$ but not at
$0$:
$\int_{-1}^{0}(-x)\varphi'=\big[-x\varphi\big]_{-1}^{0}+\int_{-1}^{0}\varphi =0+\int_{-1}^{0}\varphi$, and similarly
$\int_0^{1}x\varphi'=-\int_0^{1}\varphi$.

**Step 3.** Sum: $\int_{-1}^{1}|x|\varphi'=\int_{-1}^{0}\varphi-\int_0^1\varphi =-\int_{-1}^{1}\operatorname{sign}(x)\varphi$.

**Answer.** $v=\operatorname{sign}x$ is the weak derivative, despite $u$ having no classical
derivative at $0$.

**Check.** $u$ is continuous and piecewise $C^1$ with a corner, which is exactly the class whose
weak derivative is the piecewise derivative.

### Common mistake

Believing the weak derivative must be continuous, or that a corner rules it out. Corners are fine;
a jump in $u$ itself is not (then a delta term appears).
