# The explicit heat scheme

The explicit heat scheme advances each node from its two neighbours at the old time level. It is simple, but its time step is tied to the square of the spacing.

## The update

\(u_i^{n+1}=u_i^n+r(u_{i+1}^n-2u_i^n+u_{i-1}^n)\) with \(r=\alpha\Delta t/\Delta x^{2}\). The stencil is three points wide.

## Stability

The scheme is stable only when \(r\le 1/2\), that is \(\Delta t\le\Delta x^{2}/(2\alpha)\). Halving the spacing quarters the admissible step.

## Cost

Each step is cheap and parallel, but the step count grows like \(1/\Delta x^{2}\). The total work therefore grows like \(1/\Delta x^{4}\) for a fixed final time.

To check your understanding, write the three-point stencil, bound r by one half and count the steps.

Explicit diffusion is simple to code and expensive to refine.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (explicit heat scheme is stable only for r <= 1/2)

For $u_t=u_{xx}$ the explicit scheme
$$U_i^{n+1}=U_i^n+r\bigl(U_{i+1}^n-2U_i^n+U_{i-1}^n\bigr),\qquad r=\frac{k}{h^2},$$
is consistent to $O(k+h^2)$ and stable in the 2-norm exactly when $r\le\frac12$.

## Proof

Substituting a Fourier mode $U_i^n=g^ne^{iji\theta}$ gives $g=1-2r+2r\cos\theta=1-4r\sin^2(\theta/2)$. Stability requires $|g|\le1$ for every $\theta$, and the worst case is $\sin^2(\theta/2)=1$, where $g=1-4r$; the condition $-1\le1-4r$ is $r\le1/2$. Consistency follows from the Taylor expansions $u(t+k)=u+ku_t+O(k^2)$ and the central second difference $u_{xx}+O(h^2)$.

## Worked example

**Step 1.** $h=0.1$, $k=0.001$, so $r=0.1$, well inside the limit.
**Step 2.** The amplitude factor for the mode $\sin(\pi x)$ is $1-4(0.1)\sin^2(0.15708)=1-0.009789=0.99021$.
**Step 3.** The stability limit is $k\le h^2/2=0.005$; reaching $T=1$ takes 1000 steps at $k=0.001$ but only 200 at the limit.

**Answer.** $r=0.1$, amplitude $0.99021$ per step, versus the exact $e^{-0.009789}=0.99026$.

**Check.** The numerical and exact decay factors agree to four digits, and $r\le0.5$ holds with room to spare.

### Common mistake

choosing $k$ from accuracy alone; a refinement of $h$ forces $k$ down by $h^2$, so halving $h$ quadruples the step count.
