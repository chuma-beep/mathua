# Transformations of Random Vectors

This lesson develops the definition, the main calculation and the interpretation of the idea.

## The Jacobian

A transformation from one vector of variables to another changes density by the absolute value of the Jacobian determinant. If $u=T(x)$ is one-to-one and differentiable, then

$$f_U(u)=f_X(T^{-1}(u))\left|\det \frac{\partial x}{\partial u}\right|.$$

The determinant measures how much a small volume is stretched or compressed. A factor larger than one thins the density, and a factor smaller than one concentrates it.

For a linear map $u=Ax$, the Jacobian is the constant matrix $A$, so the density is scaled by $1/|\det A|$.

## Linear changes of variable

A shear has determinant one, so it preserves density. A diagonal scaling by $a$ and $b$ has determinant $ab$, so areas are multiplied by $ab$ and densities are divided by $ab$.

A rotation has determinant one and preserves area, which is why a rotated normal density keeps the same normalising constant. A reflection has determinant minus one, but the absolute value removes the sign.

The support must be transformed as well. A density formula without the new region of support is incomplete.

## Sums and differences

The map from $(X,Y)$ to $(S,D)=(X+Y,X-Y)$ has Jacobian determinant two in absolute value, so the joint density of the pair is half the original density expressed in the new variables.

For independent variables, the marginal density of the sum is the convolution. The transformation method recovers that result and extends it to pairs of functions that are not simply a sum.

When the map is not one-to-one, split the domain into pieces on which it is, transform each piece, and add the resulting densities.

## Theorem (the change-of-variables formula for densities)

Let $T$ be a one-to-one differentiable map on the support of a random vector $X$, with inverse $T^{-1}$ and Jacobian matrix $DT^{-1}$. Then $U=T(X)$ has density
$$f_U(u)=f_X\bigl(T^{-1}(u)\bigr)\,\bigl|\det DT^{-1}(u)\bigr|.$$
The determinant is the local volume factor of the inverse map; the absolute value makes orientation irrelevant.

## Proof

For a measurable set $A$,
$$P(U\in A)=P\bigl(X\in T^{-1}(A)\bigr)=\int_{T^{-1}(A)} f_X(x)\,dx.$$
The change-of-variables theorem for multiple integrals rewrites the right side as
$$\int_A f_X\bigl(T^{-1}(u)\bigr)\,\bigl|\det DT^{-1}(u)\bigr|\,du,$$
and the integrand is the density of $U$. The formula is local: it is the statement that probability mass is conserved while volumes are rescaled by the Jacobian. When $T$ is not one-to-one on the whole support, split the support into pieces on which it is, transform each and add.

## Worked example

Let $X$ and $Y$ be independent uniform variables on $(0,1)$ and set $S=X+Y$, $D=X-Y$. Find the marginal density of $S$ at $s=0.5$.

**Step 1.** The inverse map is $x=(s+d)/2$, $y=(s-d)/2$, whose Jacobian determinant is $|(1/2)(-1/2)-(1/2)(1/2)|=1/2$.

**Step 2.** The joint density of $(S,D)$ is therefore $1/2$ on the diamond where $0\le s+d\le2$ and $0\le s-d\le2$.

**Step 3.** For $0\le s\le1$, $d$ ranges over $[-s,s]$, a length $2s$, so $f_S(s)=\tfrac12\cdot2s=s$.

**Step 4.** At $s=0.5$, $f_S(0.5)=0.5$.

**Answer.** $f_S(s)=s$ for $0\le s\le1$ and $2-s$ for $1\le s\le2$, so $f_S(0.5)=0.5$.

**Check.** The two pieces integrate to $\tfrac12+\tfrac12=1$, and the density is continuous at $s=1$ with value 1, which is the apex of the triangular law.

### Common mistake

dropping the Jacobian factor or forgetting to transform the support. Dropping $1/2$ would give a marginal density $2s$ that integrates to 2, and keeping the old square support would integrate over points that no pair $(x,y)$ in the unit square can produce.
