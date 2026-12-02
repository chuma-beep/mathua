# Reproducing kernel Hilbert spaces

A reproducing kernel Hilbert space is a Hilbert space in which evaluation at a point is a bounded linear functional. The kernel is the representer of that functional.

## The reproducing property

Evaluation satisfies \(f(x)=\langle f,k(\cdot,x)\rangle\). The kernel reproduces the value of every function in the space.

## The representer theorem

A regularised empirical risk minimiser lies in the span of the kernel sections at the data. An \(n\)-point problem therefore has \(n\) coefficients.

## The norm

The squared norm of a combination equals the coefficient vector applied to the Gram matrix. That identity turns function penalties into finite quadratic forms.

To check your understanding, state the identity, count the coefficients and write the quadratic form.

The RKHS makes infinite-dimensional function classes computable through the kernel.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the reproducing property identifies point evaluation with an inner product)

An RKHS $\mathcal H$ with kernel $k$ satisfies $f(x)=\langle f,k(x,\cdot)\rangle_{\mathcal H}$ for every $f\in\mathcal H$, and $k(x,\cdot)$ is the representer of evaluation at $x$; consequently the norm controls pointwise values, $|f(x)|\le\|f\|\sqrt{k(x,x)}$.

## Proof

The reproducing property is the definition: the map $f\mapsto f(x)$ is continuous, so by Riesz representation it is an inner product with a unique element, which is $k(x,\cdot)$. Applying Cauchy-Schwarz to $f(x)=\langle f,k(x,\cdot)\rangle$ gives the bound, with $\|k(x,\cdot)\|^2=\langle k(x,\cdot),k(x,\cdot)\rangle=k(x,x)$.

## Worked example

**Step 1.** $k(x,y)=\min(x,y)$ on $[0,1]$, $f(x)=x^2/2$.
**Step 2.** $\langle f,k(x,\cdot)\rangle=\int_0^1f'(t)\partial_tk(x,t)dt$ with $f'=t$ gives $\int_0^x t\,dt=x^2/2$.
**Step 3.** So $f(x)=x^2/2$ is reproduced.

**Answer.** $f(x)=x^2/2$ recovered from its inner product with $k(x,\cdot)$.

**Check.** The kernel is the covariance of Brownian motion, and its RKHS is the set of functions with square-integrable derivative, which $x^2/2$ has.

### Common mistake

assuming every function belongs to the RKHS of a given kernel; the RBF RKHS contains only smooth functions, so a step function is outside it.
