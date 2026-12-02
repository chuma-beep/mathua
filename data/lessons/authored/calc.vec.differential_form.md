# Differential forms

A differential form is a field of alternating multilinear maps. One-forms eat one vector, two-forms eat two vectors, and the number of independent components is a binomial coefficient.

## One-forms and their action

A one-form a dx plus b dy plus c dz acts on a vector (p,q,r) by a p plus b q plus c r. The coefficients are functions on the space. At a point, the result is a scalar. The coordinate one-forms dx, dy and dz read the corresponding components of the vector.

## Two-forms on pairs of vectors

A two-form is alternating, so swapping the two vectors changes its sign. The basic forms dy wedge dz, dz wedge dx and dx wedge dy evaluate as 2 by 2 determinants. A general two-form is a linear combination of those determinants.

## The dimension of k-forms

On R^n, a k-form is determined by its values on every k-tuple of coordinate directions. Alternation removes the order and leaves one independent component for each k-element subset. The count is therefore the binomial coefficient C(n,k).

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (differential forms as alternating multilinear maps)

Let $U \subseteq \mathbb{R}^n$ be open. A $k$-form on $U$ is a smooth family of alternating $k$-linear maps $\omega_p : (\mathbb{R}^n)^k \to \mathbb{R}$. In coordinates every $k$-form is written uniquely as

$$\omega = \sum_{|I| = k} f_I\, dx^{i_1} \wedge \cdots \wedge dx^{i_k},$$

the sum over strictly increasing multi-indices $I = (i_1 < \cdots < i_k)$, and the dimension of the space of $k$-forms at a point is $\binom{n}{k}$.

## Proof

The coordinate functionals $dx^i$ are the linear maps $v \mapsto v_i$. Alternation forces $dx^i \wedge dx^i = 0$ and $dx^i \wedge dx^j = - dx^j \wedge dx^i$: swapping two arguments of an alternating map changes the sign, so a repeated index gives minus itself. Hence any wedge product with a repeated index vanishes, and a nonzero basis element can be sorted so its indices increase strictly. Two distinct increasing index sets give linearly independent functionals because evaluating on the corresponding coordinate vectors isolates the coefficient. The count of increasing $k$-element subsets of $n$ indices is $\binom{n}{k}$.

## Worked example

Take $n = 3$ and $\omega = x\, dy \wedge dz + y\, dz \wedge dx + z\, dx \wedge dy$ at $p = (1,2,3)$.

**Step 1.** Evaluate on $u = (1,0,0)$ and $v = (0,1,0)$. Then $dy \wedge dz(u,v) = u_y v_z - u_z v_y = 0$, $dz \wedge dx(u,v) = u_z v_x - u_x v_z = 0$, and $dx \wedge dy(u,v) = u_x v_y - u_y v_x = 1$.

**Step 2.** Assemble with the coefficients at $p$: $x = 1$, $y = 2$, $z = 3$, so $\omega_p(u,v) = 0 + 0 + 3 \cdot 1 = 3$.

**Step 3.** Check on a second pair $u = (0,0,1)$, $v = (1,0,0)$. Now $dx \wedge dy = 0$, $dy \wedge dz = 0 - 1 = -1$, $dz \wedge dx = 1 - 0 = 1$, giving $\omega_p(u,v) = 1 \cdot (-1) + 2 \cdot 1 = 1$.

**Answer.** $\omega_p((1,0,0),(0,1,0)) = 3$ and $\omega_p((0,0,1),(1,0,0)) = 1$.

**Check.** The map is antisymmetric: swapping $u$ and $v$ must negate. With $u = (0,1,0)$, $v = (1,0,0)$ the terms reverse sign and give $-3$, which the formula reproduces.

### Common mistake

Writing $dx \wedge dx$ as a nonzero basis element. A repeated index is zero by alternation, not a second symbol; an expression like $dx \wedge dx \wedge dy$ is identically zero.
