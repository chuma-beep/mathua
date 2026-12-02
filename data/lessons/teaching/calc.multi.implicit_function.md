# The Implicit Function Theorem

**Implicit function theorem:** an equation in two variables defines one variable as a function of the other near a point where the partial derivative in that variable is not zero, with the derivative given by a ratio.

## When the equation gives a function

An equation in two variables usually does not name one variable as a function of the other, but near a point it often does. The implicit function theorem says that if the partial derivative with respect to the dependent variable is not zero at the point, then the equation can be solved for that variable on a small neighbourhood, giving a differentiable function whose graph lies on the contour. The nonvanishing derivative is the condition that the contour crosses the point transversally rather than turning back on itself, which is exactly what makes a single-valued branch possible.

## The derivative formula

The derivative of the implicit function is minus the ratio of the partial derivative with respect to the independent variable to the partial derivative with respect to the dependent variable. The minus sign comes from differentiating the equation and solving for the slope, since the total derivative of the constant is zero. Differentiating again gives the second derivative and the curvature. The formula is the two-variable version of the one-variable implicit differentiation already used on circles and other curves.

## Consequences and uses

The theorem is what lets the level sets of a function be described as graphs, and it underlies the implicit and inverse function theorems in several variables, the tangent plane to a level surface, and the way constraints are handled in optimisation. In economics it gives the marginal rate of substitution as a ratio of partial derivatives. Its hypothesis is local: away from the point the branch may fail to exist or may split, which is why the conclusion is only about a neighbourhood.

## Theorem (implicit function theorem, two variables)

Let $F$ be continuously differentiable near $(a,b)$ with $F(a,b)=0$ and $F_y(a,b)\neq0$. Then there is an interval around $a$ and a unique continuously differentiable $y=\phi(x)$ on it with $\phi(a)=b$ and $F(x,\phi(x))=0$, and
$$\phi'(x)=-\frac{F_x(x,\phi(x))}{F_y(x,\phi(x))}.$$

## Proof

Apply the one-variable implicit function theorem, or derive the formula directly: differentiating $F(x,\phi(x))=0$ in $x$ gives $F_x+F_y\phi'=0$. Since $F_y$ is nonzero and continuous, it stays nonzero near $(a,b)$, so the division is legitimate and $\phi'$ is continuous.

## Worked example

The unit circle is $F(x,y)=x^2+y^2-1=0$.

**Step 1.** $F_x=2x$ and $F_y=2y$.

**Step 2.** For $y\neq0$, $\phi'(x)=-x/y$.

**Step 3.** At the point $(3/5,4/5)$ this gives $\phi'=-3/4$.

**Answer.** Near $(3/5,4/5)$ the circle is the graph $y=\sqrt{1-x^2}$ with slope $-3/4$ there.

**Check.** Differentiating $y=\sqrt{1-x^2}$ gives $y'=-x/\sqrt{1-x^2}=-x/y$, and at $x=3/5$ this is $-(3/5)/(4/5)=-3/4$.

### Common mistake

Applying the formula at $(1,0)$, where $F_y=0$, is invalid: the circle is vertical there, the tangent has infinite slope, and no function $y=\phi(x)$ describes the curve in a neighbourhood of that point.
