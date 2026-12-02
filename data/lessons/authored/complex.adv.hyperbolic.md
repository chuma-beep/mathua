# Hyperbolic functions on imaginary arguments

The hyperbolic functions are defined by \(\cosh x = \frac{e^x + e^{-x}}{2}\) and \(\sinh x = \frac{e^x - e^{-x}}{2}\). Substituting \(x = i\theta\) turns them into the trigonometric ones, with one factor of \(i\) in the sine case.

## Cosh of an imaginary angle

\(\cosh(i\theta) = \frac{e^{i\theta} + e^{-i\theta}}{2}\), which is exactly the exponential identity for \(\cos\theta\). So \(\cosh(i\theta) = \cos\theta\) for real \(\theta\), with no factor of \(i\) anywhere.

## Sinh of an imaginary angle

\(\sinh(i\theta) = \frac{e^{i\theta} - e^{-i\theta}}{2} = i\sin\theta\), using \(e^{i\theta} - e^{-i\theta} = 2i\sin\theta\). The \(i\) survives because the denominator is 2 rather than \(2i\).

So the pair is \(\cosh(i\theta) = \cos\theta\) and \(\sinh(i\theta) = i\sin\theta\). Mixing them up is the usual error, and the missing \(i\) is the tell.

## The rotation reading

The identities say that a hyperbolic rotation through an imaginary angle is an ordinary rotation. That is why the two families have parallel addition formulas and why \(\cosh^2 - \sinh^2 = 1\) becomes \(\cos^2 + \sin^2 = 1\) on the imaginary axis.

For a real angle the hyperbolic functions describe curves that open without repeating; for an imaginary angle they become the periodic trigonometric ones.

## Theorem (complex hyperbolic functions and their identity)

Define $\cosh z=(e^{z}+e^{-z})/2$ and $\sinh z=(e^{z}-e^{-z})/2$. Then both are entire with $\cosh'=\sinh$, $\sinh'=\cosh$, and
$$ \cosh^2 z-\sinh^2 z=1 $$
for all $z$. Moreover $\cosh(iz)=\cos z$ and $\sinh(iz)=i\sin z$.

## Proof

Both functions are sums of entire exponentials, hence entire, and differentiating term by term gives the derivative pair. For the identity, expand: $4\cosh^2z=(e^z+e^{-z})^2=e^{2z}+2+e^{-2z}$ and $4\sinh^2z=e^{2z}-2+e^{-2z}$; subtracting leaves $4$, so $\cosh^2-\sinh^2=1$. Substituting $iz$ into the definitions and using $e^{i\theta}=\cos\theta+i\sin\theta$ gives $\cosh(iz)=\cos z$ and $\sinh(iz)=i\sin z$.

## Worked example

Evaluate $\cosh(1+i)$ and verify the identity numerically.

**Step 1.** $\cosh(1+i)=\cosh1\cos1+i\sinh1\sin1$, using the addition formula. With $\cosh1\approx1.5431$, $\sinh1\approx1.1752$, $\cos1\approx0.5403$, $\sin1\approx0.8415$: real part $\approx0.8337$, imaginary part $\approx0.9889$.

**Step 2.** Similarly $\sinh(1+i)=\sinh1\cos1+i\cosh1\sin1\approx0.6350+1.2985i$.

**Step 3.** Compute $\cosh^2-\sinh^2$: $\cosh^2\approx(0.8337+0.9889i)^2=-0.2828+1.6490i$ and $\sinh^2\approx(0.6350+1.2985i)^2=-1.2828+1.6490i$. The difference is exactly $1$.

**Answer.** $\cosh^2(1+i)-\sinh^2(1+i)=1$, and the imaginary parts cancel as the identity requires.

**Check.** The imaginary parts agree to four decimals and the real parts differ by $1.0000$, which is the identity; any mismatch would indicate an arithmetic slip in the products.

### Common mistake

Hyperbolic functions are unbounded on the imaginary axis and bounded only in the real direction, the opposite of sine and cosine. So $\cosh(iy)=\cos y$ stays in $[-1,1]$, while $\cosh(x)$ grows like $e^x/2$; writing $|\cosh z|\le1$ for complex $z$ is false, since $\cosh(1+i)$ has modulus about $1.29$.
