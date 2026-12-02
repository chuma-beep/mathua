# Evaluating a higher-order derivative

## The power rule applied k times

The k-th derivative of a power is found by applying the power rule k times, and each application brings the current exponent down as a factor and reduces it by one. So the result is a falling product of the exponents times the exponent that remains.

For a power of x the computation is therefore a product and a subtraction, and nothing about it needs the intermediate derivatives written out.

## The falling factorial

The factors that come down are the exponents counted downward, which is the falling factorial. It is why a derivative of a power eventually reaches zero: after as many steps as the exponent, one of the factors is zero, and every later derivative of a polynomial is zero too.

That is the reason a polynomial of degree n has derivatives of every order up to n and none above.

## Evaluating at a point

Substituting the point into the k-th derivative does not need the derivative written as a function: substitute into the product form directly. The exponent that remains is the original one minus the number of steps, so a value can be computed without any intermediate algebra.

The check is that the sign follows the parity of the point and the power in the way the product says, which catches a lost factor or a forgotten step.

## Theorem (Clairaut's theorem on mixed partials)

If $f$ has continuous second partial derivatives on an open set containing $a$, then $f_{xy}(a)=f_{yx}(a)$.

## Proof

Consider the second difference
$$\Delta(h,k)=f(a+h,b+k)-f(a+h,b)-f(a,b+k)+f(a,b).$$
Applying the one-variable mean value theorem twice in the $x$ direction, $\Delta=h k\, f_{xy}(\xi,\eta)$ for some point in the rectangle; applying it twice in the $y$ direction gives $\Delta=hk\,f_{yx}(\xi',\eta')$ for another point. Divide by $hk$ and let $(h,k)\to(0,0)$; continuity of both mixed partials forces the two limits to be equal.

## Worked example

Let $f(x,y)=x^3y^2$ and compute $f_{xy}$ and $f_{yx}$ at $(1,2)$.

**Step 1.** $f_x=3x^2y^2$.

**Step 2.** Differentiate in $y$: $f_{xy}=6x^2y$.

**Step 3.** The other order: $f_y=2x^3y$, then $f_{yx}=6x^2y$.

**Step 4.** At $(1,2)$ both equal $12$.

**Answer.** $f_{xy}(1,2)=f_{yx}(1,2)=12$.

**Check.** The Hessian at $(1,2)$ is $\begin{pmatrix}6xy^2&6x^2y\\6x^2y&2x^3\end{pmatrix}=\begin{pmatrix}24&12\\12&2\end{pmatrix}$, which is symmetric, as Clairaut requires.

### Common mistake

Assuming the mixed partials always agree. For $f(x,y)=xy(x^2-y^2)/(x^2+y^2)$ away from the origin one computes $f_{xy}(0,0)=1$ and $f_{yx}(0,0)=-1$; the second partials exist but are not continuous at the origin, so the hypothesis is what fails.
