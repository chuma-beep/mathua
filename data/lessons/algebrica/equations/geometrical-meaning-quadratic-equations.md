> Content sourced from [Algebrica](https://algebrica.org/geometrical-meaning-quadratic-equations/), CC BY-NC 4.0

## From Equation to Parabola

The graphical representation of the related function \( y = ax^2 + bx + c \), associated with a [quadratic equation](<../quadratic-equations/>) \( ax^2 + bx + c = 0 \), is a [parabola](<../parabola>). Its vertex corresponds to the [maximum or minimum](<..maximum-minimum-and-inflection-points/>) point of the curve, depending on the sign of the coefficient \( a \): the vertex is a minimum if \( a > 0 \) and a maximum if \( a < 0 \). The shape and position of the parabola are determined by the values of the coefficients \( a \), \( b \), and \( c \).

  * The coefficient \( a \) controls the direction, width, and steepness of the parabola: larger [absolute values](<../absolute-value>) of \( a \) make the graph narrower, while smaller values make it wider.
  * The coefficient \( b \) influences the horizontal position of the vertex.
  * The constant term \( c \) determines the vertical shift of the entire curve.


If the parabola is expressed in standard form as \( f(x) = ax^2 + bx + c \), then:

  * If \( a > 0 \), the parabola opens upward \( \cup \) and has a minimum point.

  * If \( a < 0 \), the parabola opens downward \( \cap \) and has a maximum point.

  * In both cases, the coordinates of the vertex are given by: \[V = \left(-\frac{b}{2a},\ f\left(-\frac{b}{2a}\right)\right) \]


If the parabola is expressed in the standard form \( f(y) = ay^2 + by + c \), then:

  * If \( a > 0 \), the parabola opens to the right \( \subset \).

  * If \( a < 0 \), the parabola opens to the left \( \supset \).

  * In both cases, the vertex coordinates are given by: \[V = \left(f\left(-\frac{b}{2a}\right),\ -\frac{b}{2a}\right) \]


## Vertex and symmetry in special cases

Graphically, a generic \(y = ax^2 + bx + c\) parabola with its axis parallel to the y-axis looks like the following:

![](/diagrams/algebrica/parabola-5-1.png)

  * When \( b = 0 \) and \( c \neq 0 \) the equation becomes \(y = ax^2 + c\). The parabola has its vertex at \( V(0, c) \), and its axis of symmetry is the y-axis.

  * When Case: \( c = 0 \) and \( b \neq 0 \) the equation becomes \(y = ax^2 + bx\). The parabola has its vertex at: \[V \left( -\frac{b}{2a}, -\frac{b^2}{4a} \right) \] The parabola always passes through the origin ( 0, 0 ).

## Theorem (quadratic functions are symmetric about the vertex)

For $f(x)=ax^2+bx+c$ with $a\neq0$, the graph is a parabola with axis $x=-\tfrac{b}{2a}$ and vertex $\left(-\tfrac{b}{2a},f\left(-\tfrac{b}{2a}\right)\right)$; $f$ is even about that axis.

## Proof

Write $f$ in vertex form $a(x-h)^2+k$ with $h=-\tfrac{b}{2a}$ as shown by completing the square. Then $f(h+t)=a t^2+k=f(h-t)$, so the graph is mirror-symmetric about $x=h$, and the sign of $a$ decides whether the vertex is a minimum or a maximum.

## Worked example

**Step 1.** $f(x)=x^2-4x+1$ has axis $x=2$.
**Step 2.** $f(2)=4-8+1=-3$.
**Step 3.** $f(0)=1$ and $f(4)=1$ confirm the symmetry.

**Answer.** vertex $(2,-3)$, axis $x=2$, range $[-3,\infty)$.

**Check.** The symmetric pair $(0,1)$ and $(4,1)$ both satisfy the equation.

### Common mistake

placing the axis at $x=\tfrac{b}{2a}$ with the wrong sign.
