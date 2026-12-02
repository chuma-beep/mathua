# The Cross Product

**Cross product:** For $u = (u_1,u_2,u_3)$ and $v = (v_1,v_2,v_3)$ in $\mathbb{R}^3$, $u \times v = (u_2v_3 - u_3v_2,\; u_3v_1 - u_1v_3,\; u_1v_2 - u_2v_1)$. The result is perpendicular to both factors, and its length is the area of the parallelogram they span.

## A vector perpendicular to both factors

The formula is the determinant of a symbolic matrix whose first row is the standard basis. Swapping the factors swaps two rows, so $v \times u = -(u \times v)$: the product is anticommutative, and $u \times u = 0$.

## Worked: computing a cross product

1. $(1,2,3) \times (0,1,0) = (2\cdot0 - 3\cdot1,\; 3\cdot0 - 1\cdot0,\; 1\cdot1 - 2\cdot0) = (-3,0,1)$.
2. Check perpendicularity: $(-3,0,1) \cdot (1,2,3) = -3 + 0 + 3 = 0$ and $(-3,0,1) \cdot (0,1,0) = 0$.
3. $(1,0,1) \times (0,1,1) = (-1,-1,1)$.

## Length, area and orientation

$\|u \times v\| = \|u\|\|v\|\sin\theta$, the area of the parallelogram, so the cross product vanishes exactly when the vectors are parallel. The direction follows the right-hand rule, which is why the product changes sign when the order changes. In physics the same object gives torque and angular momentum.

## Theorem (the cross product and the Lagrange identity)

For $a,b\in\mathbb R^3$, $a\times b$ is the formal determinant with rows $e_1,e_2,e_3$, $a$, $b$. It is orthogonal to both inputs, $\|a\times b\|=\|a\|\|b\|\sin\theta$, and $\|a\times b\|^2+\|a\cdot b\|^2=\|a\|^2\|b\|^2$.

## Proof

Orthogonality is immediate from the determinant having two equal rows when $a$ (or $b$) is substituted for $e_i$. For the norm, expand the Lagrange identity in coordinates: $\|a\times b\|^2=\sum_{i<j}(a_ib_j-a_jb_i)^2$ equals $\|a\|^2\|b\|^2-(a\cdot b)^2$ by the two-square identity. Since $a\cdot b=\|a\|\|b\|\cos\theta$, the second term is $\|a\|^2\|b\|^2\cos^2\theta$, giving the sine formula.

## Worked example

Take $a=(1,2,3)$, $b=(4,5,6)$.

**Step 1.** $a\times b=(2\cdot6-3\cdot5,\;3\cdot4-1\cdot6,\;1\cdot5-2\cdot4)=(-3,6,-3)$.

**Step 2.** $\|a\times b\|=\sqrt{9+36+9}=\sqrt{54}=7.3485$.

**Step 3.** $\|a\|\|b\|=\sqrt{14}\sqrt{77}=3.7417\cdot8.7750=32.833$, so $\sin\theta=7.3485/32.833=0.22381$ and $\theta=12.93^\circ$.

**Answer.** $a\times b=(-3,6,-3)$, area of the parallelogram $7.3485$.

**Check.** $(-3,6,-3)\cdot(1,2,3)=-3+12-9=0$ and $(-3,6,-3)\cdot(4,5,6)=-12+30-18=0$.

### Common mistake

Dropping the sign of the middle component. The pattern is $+,-,+$ across the components because of the cofactor alternation.
