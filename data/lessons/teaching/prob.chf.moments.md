# Moments from the Characteristic Function

**Moments:** if the characteristic function is differentiable enough at zero, its derivatives give the moments, $\varphi'(0) = i E[X]$ and $\varphi''(0) = -E[X^2]$.

## Differentiating under the expectation

Differentiating the transform with respect to the parameter brings down a factor of $iX$ each time, so the derivatives at zero encode the moments. The first derivative at zero is $i$ times the mean and the second is minus the second moment. This is the same idea as the moment generating function, made safe by the bounded exponential.

## Worked: the Bernoulli variance

A variable taking zero and one with probability one half each has transform one half plus one half times the exponential. Differentiating twice at zero gives the second moment one half and the mean one half, so the variance is one half minus one quarter, which is 0.25. The transform carries the full moment sequence in its derivatives at the origin.

## Second moment and variance

The second derivative gives the second moment directly, and the variance is the second moment minus the square of the first. Because the transform always exists, these moments can be read whenever the derivatives exist, even when the moment generating function does not converge. The only price is the imaginary unit, which disappears in the final real answer.

## Theorem (moments from derivatives at zero)

If $E|X|^n<\infty$, then $\varphi$ is $n$ times differentiable and
$$\varphi^{(k)}(0)=i^kE[X^k],\qquad k=0,1,\dots,n.$$
In particular $\varphi'(0)=iE[X]$ and $\varphi''(0)=-E[X^2]$.

## Proof

Differentiating $e^{itX}$ with respect to $t$ brings down a factor $iX$ each time, so the $k$-th derivative of the integrand is $(iX)^ke^{itX}$, whose modulus is $|X|^k$. The moment hypothesis makes that integrand integrable, so dominated convergence licenses differentiating under the expectation and setting $t=0$ gives $i^kE[X^k]$.

### Common mistake

treating $\varphi'(0)$ as the mean. It equals $i$ times the mean, and $\varphi''(0)$ is minus the second moment; the imaginary unit must be divided out before comparing with real moments.
