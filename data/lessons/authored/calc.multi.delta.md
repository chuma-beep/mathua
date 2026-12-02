# The Dirac delta in several variables

The Dirac delta in several variables is a unit source concentrated at a point.

## The defining property

Integrating \(\delta(x-a)\) against a test function returns the value at \(a\).

In two variables the delta is a product of one-dimensional deltas, so the total mass is 1. Integrating \(\delta(x-a)\delta(y-b)\phi(x,y)\) over the plane gives \(\phi(a,b)\), the value at the chosen point.

For \(\phi=1+x+y\) at the point \((1,2)\) the result is 4.

## Scaling and translation

Scaling brings the absolute value of the Jacobian determinant, so in \(n\) dimensions \(\delta(cx)\) equals \(\delta(x)/|c|^{n}\).

Translation moves the point without changing the mass. In the plane \(\delta(2x)\) contributes a factor \(1/4\), so its integral against the constant 8 is 2.

## The delta as a measure

The delta is a measure that gives mass 1 to any set containing the origin and 0 to any set avoiding it.

Composing with a smooth function \(g\) produces a measure on the level set, weighted by \(1/|\nabla g|\). For \(g=x^{2}+y^{2}-1\) the level set is the unit circle, where \(|\nabla g|=2\).

The mass there is the length \(2\pi\) divided by 2, which is \(\pi\).

The measure reading is the one that survives approximation.

## Theorem (the delta distribution and its scaling)

The delta is the distribution $\langle\delta,\varphi\rangle=\varphi(0)$, and for $a\ne0$
$\delta(ax)=\frac{1}{|a|}\delta(x)$; its derivative satisfies
$\langle\delta',\varphi\rangle=-\varphi'(0)$.

## Proof (derivation)

Take a mollifier $\rho_\varepsilon$ with $\int\rho_\varepsilon=1$ and support in
$|x|<\varepsilon$. For continuous $\varphi$, $|\int\rho_\varepsilon\varphi-\varphi(0)|\le \sup_{|x|<\varepsilon}|\varphi(x)-\varphi(0)|\to0$, so the mollifiers converge to $\delta$. For the
scaling, integrate against a test function and substitute $y=ax$: with $a>0$
$\int\delta(ax)\varphi(x)dx=\frac1a\varphi(0)$; with $a<0$ the substitution flips the limits and
adds a sign, giving $\frac{1}{|a|}$ in both cases. Integration by parts in the definition of the
distributional derivative gives $\langle\delta',\varphi\rangle=-\varphi'(0)$.

## Worked example

Evaluate $\int_{\mathbb{R}}\delta(x-2)(x^2+1)\,dx$.

**Step 1.** By definition $\langle\delta(\cdot-2),\varphi\rangle=\varphi(2)$ with
$\varphi(x)=x^2+1$.

**Step 2.** $\varphi(2)=4+1=5$.

**Step 3.** Sanity check with the scaling rule: $\delta(2(x-1))=\frac12\delta(x-1)$, whose action
on $\varphi$ is $\frac12\varphi(1)=\frac12\cdot2=1$, matching $\int\delta(y)(y/2+1)\frac{dy}{2}$.

**Answer.** The integral equals $5$.

**Check.** Using $\int\delta(x-2)f(x)dx=f(2)$ with a constant $f\equiv1$ gives $1$; the extra
$x^2$ contributes $4$, and indeed $1+4=5$.

### Common mistake

Writing $\delta(x)^2$, $\delta(x)/x$ or "$\delta(0)=\infty$" as if the delta were a function. It is
a functional; only integrals against test functions are defined.
