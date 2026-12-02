> Content sourced from [Algebrica](https://algebrica.org/trigonometric-equations/), CC BY-NC 4.0

Trigonometric equations are [equations](<../equations>) in which the unknown appears as the argument of trigonometric functions. There are various types of such equations, each with its corresponding solution method, as outlined below. In this first part, we will explore how to solve simple trigonometric equations of the form:

\[\sin(x) = m, \quad \cos(x) = m , \quad \tan(x) = m, \quad … \]

as well as equations of the type:

\[\sin[f(x)], \quad \cos[f(x)], \quad \tan[f(x)], \quad … \]

and so on.


## Simple Trigonometric Equations

Let’s start with the simplest cases. Consider, for example, equations involving a single trigonometric function of the form:

\[\sin(x) = m \tag{1}\]

To solve this equation, we need to determine all angles \( x \) whose [sine](<../sine-and-cosine>) equals \( m \). Since the sine function is defined in the range \( -1 \leq m \leq 1 \), this constraint must be satisfied; otherwise, the equation has no real solutions and is considered impossible. On the [unit circle](<../unit-circle>), we can visualize this equation by drawing a horizontal line at \( y = m \) which intersects the circle at two points in the first and second quadrants, provided that \( -1 \leq m \leq 1 \).

![](/diagrams/algebrica/trigonometric-equations-1.png)

These intersection points correspond to two angles:

\[x = \alpha \quad \text{and} \quad x = \pi - \alpha \]

where \( \alpha \) is the reference angle satisfying \( \sin(\alpha) = m \) in the principal range \( [0, \pi] \). Since the sine function is periodic with period \( 2\pi \), the general solution can be written as:

\[x = \alpha + 2k\pi, \quad x = \pi - \alpha + 2k\pi, \quad k \in \mathbb{Z} \]

where \( k \) is any [integer](<../integers/>), accounting for the periodic nature of the [sine function](<../sine-function>).


For example, we want to solve the equation \(\cos x = 1/2\) within the interval \( [0, 2\pi] \). Let’s plot a line at the value \(1/2\) on the graph of the [cosine function](<../cosine-function>).

![](/diagrams/algebrica/trigonometric-equations-2.png)

From known [cosine](<../sine-and-cosine>) values, we recall that:

\[\cos\left(\frac{\pi}{3}\right) = \frac{1}{2} \]

Since cosine is positive in the first and fourth quadrants, the two solutions within the given interval are:

\[x_1 = \frac{\pi}{3}, \quad x_2 = \frac{5\pi}{3} \]


Let’s now try to solve the equation \( \tan x = 2 \). Let’s plot a line at the value 2 on the graph of the [tangent function](<../tangent-function>).

![](/diagrams/algebrica/trigonometric-equations-3.png)

To determine the solutions, we first identify the principal angle \( x \) such that:

\[\tan x = 2\]

Since the tangent function is periodic with period \( \pi \) the general solution is:

\[x = \arctan(2) + k\pi, \quad k \in \mathbb{Z} \]

where \( k \) is any integer, representing all possible solutions.

When the tangent value isn’t one of the commonly used ones, we can apply the arctangent, the inverse of the tangent, to determine the principal angle. This approach allows us to compute the corresponding angle directly without relying on standard tangent values. The same principle applies to other inverse trigonometric functions, such as [arcsin](<../arcsine-and-arccosine>) e and [arccosine](<../arcsine-and-arccosine>), which enable us to find the respective angles for any given sine or cosine values.


## Trigonometric Equations Solvable by Substitution

Another example of trigonometric equations are those that are generally solved by substitution and are of the form:

\[\sin[f(x)] = m \tag{2} \]

To solve such an equation, first ensure that \( m \) is within the interval \([-1,1]\), which is the valid range for the sine function. Then, apply a substitution to \( f(x) \) to simplify the equation and solve it more easily. For example, consider the equation

\[\sin(2x) = \frac{1}{2} \]

Since \(1/2\) is within the valid range, we set \(2x\) equal to the angles whose sine is \(1/2\). We know that if \(\sin(u) = 1/2\), then:

\[u = \frac{\pi}{6} + 2\pi k \quad \text{or} \quad u = \frac{5\pi}{6} + 2\pi k, \quad k \in \mathbb{Z} \]

Substituting \(u = 2x\) into these expressions, we obtain:

\[2x = \frac{\pi}{6} + 2\pi k \quad \text{or} \quad 2x = \frac{5\pi}{6} + 2\pi k \]

Dividing both equations by 2, the solutions for \( x \) are:

\[x = \frac{\pi}{12} + \pi k \quad \text{or} \quad x = \frac{5\pi}{12} + \pi k, \quad k \in \mathbb{Z} \]


## Example

Solve the equation:

\[\cos(3x + 2) = \frac{1}{\sqrt{2}} \]


We first recall that \( \cos u = \frac{1}{\sqrt{2}} \) has solutions at

\[u= \frac{\pi}{4} + 2k\pi \quad \text{or} \quad u = -\frac{\pi}{4} + 2k\pi, \quad k \in \mathbb{Z}. \]

Setting \( 3x + 2 \) equal to these solutions, we obtain the two equations:

\[3x + 2 = \frac{\pi}{4} + 2k\pi \]

\[3x + 2 = -\frac{\pi}{4} + 2k\pi \]


Subtracting 2 from both sides:

\[3x = \frac{\pi}{4} - 2 + 2k\pi \]

\[3x = -\frac{\pi}{4} - 2 + 2k\pi \]

Dividing everything by 3, we find:

\[x = \frac{\pi}{12} - \frac{2}{3} + \frac{2k\pi}{3} \]

\[x = -\frac{\pi}{12} - \frac{2}{3} + \frac{2k\pi}{3}, \quad k \in \mathbb{Z} \]

Thus, the general solutions can be written as:

\[x = \frac{\pi - 8}{12} + \frac{2k\pi}{3} \]

\[x = \frac{-\pi - 8}{12} + \frac{2k\pi}{3}, \quad k \in \mathbb{Z} \]

These represent all possible values of \( x \) that satisfy the given equation.

## Theorem (Solving a basic trigonometric equation)

The equation $\sin\theta = c$ with $|c| \le 1$ has solutions $\theta = \alpha + 2k\pi$ and $\theta = \pi - \alpha + 2k\pi$, where $\alpha = \arcsin c$. Similarly $\cos\theta = c$ has $\theta = \pm\alpha + 2k\pi$ with $\alpha = \arccos c$, and $\tan\theta = c$ has $\theta = \arctan c + k\pi$.

## Proof

The unit-circle point with a given sine has a fixed $y$-coordinate, met at the angle $\alpha$ and at its reflection $\pi - \alpha$; periodicity repeats both. For cosine the fixed $x$-coordinate is met at $\pm\alpha$; for tangent the ratio repeats every $\pi$. Completeness follows because the inverse functions are bijective on their branches and periodicity covers the rest.

## Worked example

Solve $2\cos\theta - 1 = 0$ for $\theta \in [0, 2\pi)$.

**Step 1.** $\cos\theta = 1/2$.

**Step 2.** $\alpha = \pi/3$, so the solutions are $\pm\pi/3$ plus periods.

**Step 3.** Inside $[0,2\pi)$ these are $\pi/3$ and $5\pi/3$.

**Answer.** $\theta \in \{\pi/3, 5\pi/3\}$.

**Check.** $\cos(\pi/3) = 1/2$ and $\cos(5\pi/3) = 1/2$, and no other point in the interval has that cosine.

### Counterexample

Dividing by a trigonometric factor can destroy solutions, which is why factoring is safer than cancelling. The equation $\sin\theta\cos\theta = \cos\theta$ has solutions where $\cos\theta = 0$, namely $\pi/2$ and $3\pi/2$, as well as $\sin\theta = 1$; cancelling the cosine loses the first two. Every solution of the cancelled factor must be checked against the original.
