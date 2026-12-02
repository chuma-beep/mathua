# Convolution and Laplace Transforms

**Convolution:** for functions $f, g$ on $[0, \infty)$, the product-like integral $(f*g)(t) = \int_0^t f(\tau) g(t-\tau) d\tau$. Its Laplace transform is an ordinary product: $L(f*g) = L(f) \cdot L(g)$.

## Worked: one convolved with one

Compute $(1*1)(t)$:
1. Insert $f = g = 1$: $(1*1)(t) = \int_0^t 1 \cdot 1 \, d\tau$.
2. The integrand is 1, so the integral is $t$.
3. Check via Laplace: $L(1) = 1/s$, product $1/s^2$, whose inverse is $t$.

So convolving the constant function with itself grows the ramp $t$.

## Worked: Laplace of a convolution

Take $L(f) = 1/s$ and $L(g) = 1/s$:
1. By the convolution theorem, $L(f*g) = (1/s)(1/s) = 1/s^2$.
2. Invert: $1/s^2$ is the transform of $t$.
3. So $(f*g)(t) = t$ without ever doing the time-domain integral.

So the theorem trades an integral for a multiplication plus a table lookup.

## Worked: one convolved with an exponential

Take $f(t) = 1$ and $g(t) = e^t$:
1. Transforms: $L(f) = 1/s$, $L(g) = 1/(s-1)$, so $L(f*g) = 1/(s(s-1))$.
2. Partial fractions: $1/(s-1) - 1/s$.
3. Invert term by term: $e^t - 1$. Direct check: $\int_0^t e^{\tau} d\tau = e^t - 1$.

So convolution is commutative ($f*g = g*f$) and associative, exactly mirroring multiplication in the transform domain.

## Theorem (convolution theorem)

With $(f*g)(t)=\int_0^t f(\tau)g(t-\tau)\,d\tau$, one has
$$\mathcal L\{f*g\}=F(s)G(s).$$

## Proof

$\int_0^\infty e^{-st}\int_0^t f(\tau)g(t-\tau)\,d\tau\,dt=\iint_{0\le\tau\le t}e^{-st}f(\tau)g(t-\tau)\,d\tau\,dt$. Substituting $u=t-\tau$ turns the region into $\tau,u\ge0$ and the integrand into $e^{-s\tau}f(\tau)\,e^{-su}g(u)$, a product of two independent integrals, equal to $F(s)G(s)$ by Fubini under the exponential-order hypothesis.

## Worked example

Invert $F(s)=\frac{1}{s(s+1)}$ by convolution.

**Step 1.** $\frac1{s(s+1)}=\frac1s\cdot\frac1{s+1}$, i.e. the transforms of $1$ and $e^{-t}$.

**Step 2.** $(1*e^{-t})(t)=\int_0^t e^{-(t-\tau)}\,d\tau=e^{-t}(e^{t}-1)=1-e^{-t}$.

**Answer.** $f(t)=1-e^{-t}$.

**Check.** $\mathcal L\{1-e^{-t}\}=\frac1s-\frac1{s+1}=\frac{1}{s(s+1)}$ and $f(0)=0$.

### Common mistake

Replacing convolution by ordinary multiplication of the functions. $\mathcal L^{-1}\{FG\}$ is $\int_0^tf(\tau)g(t-\tau)d\tau$, which is not $f(t)g(t)$ — for the example above, $1\cdot e^{-t}\ne1-e^{-t}$.
