# Functions of Several Variables

A function of several variables assigns one output to a point with several coordinates. Its domain, range and graph are richer than in one variable.

## Inputs and outputs

A function \(f(x,y)\) takes a point \((x,y)\) in the plane and returns a real number. The domain is the set of points where the formula is defined, and the range is the set of output values. Evaluating the function means substituting both coordinates.

For \(f(x,y)=x^2+2y\), the value at \((3,1)\) is \(9+2=11\). The order of the coordinates matters: at \((1,3)\) the value is \(1+6=7\), not 11.

## Domain and range

Square roots require a nonnegative argument, and logarithms require a positive argument. For \(f(x,y)=\sqrt{9-x-y}\), the domain is \(x+y\le 9\). For \(g(x,y)=\ln(9-x-y)\), the boundary is excluded, so the domain is \(x+y<9\).

The range of \(\sqrt{9-x-y}\) is \([0,\infty)\), because the square root is never negative. The range of \(x^2+y^2+1\) is \([1,\infty)\), because the sum of squares is at least zero.

## Graphs and level sets

The graph of \(z=f(x,y)\) is a surface in three dimensions. A level set fixes the output and looks at the corresponding points in the plane. For \(f(x,y)=x^2+y^2\), the level set \(f=9\) is the circle of radius 3.

Level sets compress a three-dimensional graph into a two-dimensional picture. Closely spaced level curves mean the function changes quickly, while widely spaced curves mean it changes slowly.

## Derivation

Write $f:\mathbb{R}^2\to\mathbb{R}$ as $f(x,y)$. The partial derivative with respect to $x$ at $(a,b)$ is the ordinary derivative of the one-variable function $t\mapsto f(t,b)$ at $t=a$, so every rule for single-variable derivatives applies while the other variable is frozen. The gradient $\nabla f=(f_x,f_y)$ collects both partials, and it points in the direction of steepest increase because the directional derivative in a unit direction $u$ is $\nabla f\cdot u$, which is largest when $u$ is parallel to $\nabla f$.

## Worked example

Let $f(x,y)=\ln(x^2+y^2-1)$.

**Step 1.** The logarithm needs a positive argument, so the domain is $x^2+y^2>1$: the plane with the closed unit disc removed.

**Step 2.** Differentiate with the chain rule, treating $y$ as a constant:
$$f_x=\frac{2x}{x^2+y^2-1}.$$

**Step 3.** By symmetry $f_y=\dfrac{2y}{x^2+y^2-1}$.

**Step 4.** Evaluate at $(2,1)$, where $x^2+y^2-1=4$: $f_x=1$ and $f_y=\tfrac12$.

**Answer.** $\nabla f(2,1)=(1,\tfrac12)$, and the directional derivative in the unit direction $u=(3/5,4/5)$ is $1\cdot\tfrac35+\tfrac12\cdot\tfrac45=\tfrac{3}{5}+\tfrac{2}{5}=1$.

**Check.** Moving from $(2,1)$ by $0.01u$ changes $f$ by about $0.01$; directly, $f(2.006,1.008)=\ln(4.012036+1.016064-1)=\ln 4.0281\approx1.39315$ against $f(2,1)=\ln4\approx1.38629$, a change of $0.00686$, and the second-order term accounts for the difference.

### Common mistake

Differentiating $\ln(x^2+y^2-1)$ as $1/(x^2+y^2-1)$ forgets the inner derivative $2x$; the chain rule is not optional.
