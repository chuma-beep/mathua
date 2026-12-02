# Interior, Closure and Boundary

**Three regions:** For a set $A$ in a space $X$, the interior is the largest open set inside $A$, the closure is the smallest closed set containing $A$, and the boundary is the set of points every neighbourhood of which meets both $A$ and its complement.

## The three regions of a set

The interior and the boundary are disjoint, the closure is the union of the interior and the boundary, and every point of the space falls into exactly one of the interior, the exterior and the boundary. For the open interval $(0,1)$ in $\mathbb{R}$, the interior is $(0,1)$, the boundary is $\{0,1\}$, and the closure is $[0,1]$.

## Worked: the boundary of a closed interval

1. Take $A = [0, 2]$ in $\mathbb{R}$.
2. Near 0 every ball reaches negative numbers and points of $A$, so 0 is a boundary point.
3. Near 2 the same happens, and every other point is interior; the boundary is $\{0, 2\}$, two points.

## Interior points versus limit points

An interior point has a ball entirely inside $A$; a limit point has every ball meeting $A$ at another point, but the ball may leave $A$. In $[0,2]$ every point is a limit point, while only the points strictly between 0 and 2 are interior. An isolated point such as 1 in $\{1,2,3\}$ is neither interior nor a limit point.

## Theorem

**Theorem.** In a metric space, $\operatorname{int} A = \{x : B(x,r)\subseteq A \text{ for some } r>0\}$, and this set is the largest open subset of $A$. Moreover
$$ X \setminus \operatorname{int} A = \overline{X\setminus A}, \qquad \partial A = \overline{A}\cap\overline{X\setminus A}. $$

## Proof

Let $I$ be the set on the right. Each $x \in I$ has a ball inside $A$, and that ball is open, so $I$ is a union of open sets and is open; clearly $I \subseteq A$. If $U \subseteq A$ is open and $x \in U$, then some ball around $x$ lies in $U \subseteq A$, so $x \in I$. Hence $I$ contains every open subset of $A$, which proves maximality.

For the complement identity, $x \in \operatorname{int} A$ iff some ball around $x$ misses $X\setminus A$ iff $x \notin \overline{X\setminus A}$. The boundary formula follows by applying the same identity to $X\setminus A$ and using $\overline{A} = X \setminus \operatorname{int}(X\setminus A)$. $\square$

## Worked example

Compute the interior, closure and boundary of $A=[0,1)\cup\{2\}$ in $\mathbb{R}$.

**Step 1.** Interior: points of $(0,1)$ have room on both sides inside $A$, so $(0,1)\subseteq\operatorname{int}A$. The point $0$ has no ball inside $A$ (every ball contains negative numbers), and $2$ is isolated, so $\operatorname{int}A=(0,1)$.

**Step 2.** Closure: $[0,1]$ is the closure of $[0,1)$, and $2$ is already closed, so $\overline{A}=[0,1]\cup\{2\}$.

**Step 3.** Boundary: $\overline{A}\setminus\operatorname{int}A = \{0,1,2\}$.

**Answer.** Interior $(0,1)$, closure $[0,1]\cup\{2\}$, boundary $\{0,1,2\}$.

**Check.** The boundary points are exactly those every ball around which meets both $A$ and its complement: near $1$, $A$ contains points below and the complement contains points above; near $2$, the complement fills the punctured ball.

### Counterexample

$\operatorname{int}\mathbb{Q}=\emptyset$ and $\overline{\mathbb{Q}}=\mathbb{R}$, so $\partial\mathbb{Q}=\mathbb{R}$. A set can therefore equal its boundary while being dense, which is why "boundary" must not be pictured as a curve: the formulas above, not the picture, are the definition.
