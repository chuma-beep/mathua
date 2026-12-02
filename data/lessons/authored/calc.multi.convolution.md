# Multivariable convolution

Multivariable convolution combines two functions by sliding one over the other. On a finite grid it is a circular sum over all shifts.

## Definition

The convolution of f and g at a point sums f at one position times g at the reflected displacement. Each output point uses all input pairs. On a 2 by 2 grid the wrap-around makes the sum finite.

## Fourier product

The Fourier transform turns convolution into pointwise multiplication. This is why convolution is central in signal processing and partial differential equations. The total mass of the convolution is the product of the total masses.

## A point value

To compute one convolution value, list the four contributing pairs and add their products. The wrap-around indices are taken modulo two. The result is an integer when the inputs are integers.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (convolution and its transform)

For $f,g\in L^1(\mathbb{R})$ define $(f*g)(t)=\int f(\tau)g(t-\tau)\,d\tau$. Then $f*g$ is defined almost everywhere, $\|f*g\|_1\le\|f\|_1\|g\|_1$, convolution is commutative and associative, and with $\hat f(\xi)=\int f(t)e^{-i\xi t}dt$,

$$\widehat{f*g}(\xi)=\hat f(\xi)\,\hat g(\xi).$$

## Proof

Substitute $u=t-\tau$ and apply Fubini to $\iint|f(\tau)g(t-\tau)|d\tau\,dt=\|f\|_1\|g\|_1$, which gives both the bound and integrability almost everywhere. For the transform, write the double integral, substitute $u=t-\tau$, and factor: $\iint f(\tau)g(u)e^{-i\xi(\tau+u)}d\tau\,du=\hat f(\xi)\hat g(\xi)$. Commutativity follows from the substitution $\sigma=t-\tau$, and associativity from Fubini again.

## Worked example

Convolve the unit pulse $f=1$ on $[0,1]$ (and $0$ elsewhere) with itself.

**Step 1.** For $t\in[0,1]$, the condition $0\le t-\tau\le1$ gives $\tau\in[0,t]$, so $(f*f)(t)=t$.

**Step 2.** For $t\in[1,2]$, it gives $\tau\in[t-1,1]$, so $(f*f)(t)=2-t$.

**Step 3.** Outside $[0,2]$ the overlap is empty and the value is $0$.

**Answer.** $f*f$ is the triangle of height $1$ on $[0,2]$, with area $1$.

**Check.** $\hat f(\xi)=(1-e^{-i\xi})/(i\xi)$, so $\widehat{f*f}=\hat f^2$, whose value at $\xi=0$ is $1$; the triangle's area is $\tfrac12\cdot2\cdot1=1$, consistent with $\widehat{f*f}(0)=\int(f*f)$.

### Common mistake

Treating convolution as pointwise multiplication of the functions. The transform turns convolution into multiplication, not the functions themselves; $(f*g)(t)$ is an average of $f$ weighted by $g$ shifted to $t$, and it is generally smoother than either factor, as the triangle above is smoother than the pulse.
