# The slope of a polar curve

## The derivative in polar form

A polar curve has \(x = r\cos\theta\) and \(y = r\sin\theta\) with \(r\) a function of the angle, so it is a parametrised curve in disguise. Differentiating both and dividing gives

\[
\frac{dy}{dx} = \frac{r'\sin\theta + r\cos\theta}{r'\cos\theta - r\sin\theta}.
\]

The formula is not worth memorising as a formula: it is worth recognising that the curve is parametrised and that the derivatives are the two in the quotient.

## Where it simplifies

For a circle the radius is constant, so \(r' = 0\) and the slope reduces to \(-\cot\theta\), which is the tangent to a circle at the point angle \(\theta\) measures. That special case is a good check on the general formula, since the geometry of a circle is known independently.

At a point where the denominator vanishes the ratio is undefined, which corresponds to a vertical tangent: the same failure the parametric form has, and the honest answer there.

## Checking against the geometry

Every polar derivative can be checked by drawing the point and asking which way the curve is heading. A slope of \(-1\) at 45 degrees says the tangent runs down and to the right, which is what a circle's tangent does at that point.

That check is worth doing because the two terms in the quotient are easy to transpose, and the drawing catches the error in a second.

## Theorem (slope of a polar curve)

If $r$ is differentiable and the curve $r=r(\theta)$ passes through a point where the denominator below is non-zero, its slope there is
$$\frac{dy}{dx}=\frac{r'(\theta)\sin\theta+r(\theta)\cos\theta}{r'(\theta)\cos\theta-r(\theta)\sin\theta},$$
where $x=r\cos\theta$ and $y=r\sin\theta$.

## Proof

Differentiate the parametric description with respect to $\theta$:
$$\frac{dx}{d\theta}=r'\cos\theta-r\sin\theta,\qquad \frac{dy}{d\theta}=r'\sin\theta+r\cos\theta .$$
Where $dx/d\theta\ne0$ the curve is locally the graph of $y$ as a function of $x$ by the inverse function theorem, and the chain rule gives $dy/dx=(dy/d\theta)/(dx/d\theta)$, which is the stated quotient. Points where $dx/d\theta=0$ but $dy/d\theta\ne0$ have a vertical tangent and the slope is infinite; points where both vanish need a limit.

## Worked example

Find the slope of the cardioid $r=1+\cos\theta$ at $\theta=\pi/2$.

**Step 1.** Evaluate the point: $r=1$, so $x=1\cdot\cos(\pi/2)=0$ and $y=1\cdot\sin(\pi/2)=1$.

**Step 2.** Compute $r'=-\sin\theta=-1$ at $\theta=\pi/2$.

**Step 3.** Numerator: $r'\sin\theta+r\cos\theta=(-1)(1)+1\cdot0=-1$.

**Step 4.** Denominator: $r'\cos\theta-r\sin\theta=(-1)(0)-1\cdot1=-1$.

**Step 5.** Divide: $(-1)/(-1)=1$.

**Answer.** The tangent slope at $(0,1)$ is $1$.

**Check.** Near $\theta=\pi/2$ the cardioid passes through $(0,1)$ moving with $dx/d\theta=-1$ and $dy/d\theta=-1$, so it heads down and to the left at $45^\circ$; a line of slope $1$ through the same point has direction $(1,1)$, which is opposite to $(-1,-1)$ and therefore the same line. The geometry agrees.

### Common mistake

Differentiating $y=r\sin\theta$ while treating $r$ as constant. Because $r$ depends on $\theta$, both terms of the product rule appear; dropping $r'\sin\theta$ gives the slope of a circle of the same instantaneous radius, not of the curve.
