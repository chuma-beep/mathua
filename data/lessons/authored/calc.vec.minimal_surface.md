# Minimal surfaces

A minimal surface is a surface whose area is stationary under small deformations. Its mean curvature is zero.

## Area functional

The area of a graph is the integral of the square root of one plus the squared partial derivatives. For a plane, the integrand is constant. The area is the plane's slope factor times the domain area.

## The minimal-surface equation

The first variation of area gives the minimal-surface equation. Its coefficients involve the first and second derivatives of the height function. A plane satisfies the equation because its second derivatives vanish.

## The catenoid check

The catenoid is the surface of revolution of a catenary. It is a classic non-planar minimal surface. A plane is the simplest minimal surface and a useful check on the signs.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (zero mean curvature characterises minimal graphs)

For a graph $z=f(x,y)$ the area is $A(f)=\iint\sqrt{1+f_x^2+f_y^2}\,dx\,dy$. The first variation under a normal perturbation $\varphi$ is $\delta A=-2\iint H\varphi\,dS$, where $H$ is the mean curvature. Hence $f$ is critical for area exactly when

$$(1+f_y^2)f_{xx}-2f_xf_yf_{xy}+(1+f_x^2)f_{yy}=0 .$$

## Proof

Differentiating $A(f+\varepsilon\varphi)$ gives $\iint\frac{f_x\varphi_x+f_y\varphi_y}{\sqrt{1+|\nabla f|^2}}$. Integrate by parts and collect the normal component: the integrand becomes $-2H\varphi\sqrt{1+|\nabla f|^2}$, which is the stated variation because $dS=\sqrt{1+|\nabla f|^2}dx\,dy$. For every compactly supported $\varphi$ to give zero variation, the coefficient must vanish pointwise; multiplying the vanishing of $2H$ by $\sqrt{1+|\nabla f|^2}$ and clearing denominators gives the displayed equation.

## Worked example

Show $f(x,y)=\ln\dfrac{\cos x}{\cos y}$ is minimal on the square $|x|,|y|<\pi/2$.

**Step 1.** Write $f=\ln\cos x-\ln\cos y$, so $f_x=-\tan x$, $f_y=\tan y$.

**Step 2.** Then $f_{xx}=-\sec^2x$, $f_{yy}=\sec^2 y$, and $f_{xy}=0$.

**Step 3.** The left side is $(1+\tan^2y)(-\sec^2x)+(1+\tan^2x)(\sec^2y)=-\sec^2y\sec^2x+\sec^2x\sec^2y$.

**Step 4.** That is $0$ identically, so the mean curvature vanishes.

**Answer.** $f$ is a minimal surface (Scherk's first surface) wherever it is defined.

**Check.** At $(0.3,0.1)$, $f=\ln(0.95534/0.99500)=\ln 0.96014=-0.04068$; both second derivatives are finite and their combination in Step 3 cancels exactly, as the algebra shows.

### Common mistake

Assuming a minimal surface is the one of least area among all surfaces with the same boundary. A minimal surface is only stationary, and a large piece of a catenoid can have more area than the two spanning discs; the comparison needs the second variation.
