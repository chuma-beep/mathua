# The sum of residues

The sum of all residues of a rational function on the Riemann sphere is zero, so the residue at infinity is minus the finite sum.

## Finite sum

Sum the residues at every finite pole of a rational function.

## Infinity

The residue at infinity completes the sum, so it equals the negative of the finite total.

## Total

Including infinity, the residues of a rational function add to zero on the sphere.

To check your understanding, list the finite poles, negate the finite total and add every residue.

Residues are conserved on the sphere, with infinity carrying the balancing term.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (residues on the Riemann sphere sum to zero)

Let $f$ be meromorphic on the Riemann sphere with finitely many poles $a_1,\dots,a_n \in \mathbb{C}$. Then
$$\sum_{k=1}^{n}\operatorname{Res}(f,a_k) + \operatorname{Res}(f,\infty) = 0, \qquad \operatorname{Res}(f,\infty) = -\operatorname{Res}\!\left(\frac{1}{w^2}f\!\left(\frac1w\right), 0\right).$$

## Proof

Take a circle $C_R$ enclosing every finite pole and apply the residue theorem: $\oint_{C_R} f\,dz = 2\pi i\sum_k \operatorname{Res}(f,a_k)$ and this value is independent of $R$ once $R$ is large. Substituting $z = 1/w$ on the circle gives $\oint_{C_R} f\,dz = \oint_{|w|=1/R} f(1/w)\left(-\frac{dw}{w^2}\right)$, which by Cauchy's theorem equals $-2\pi i \operatorname{Res}\left(f(1/w)/w^2, 0\right)$. Equating the two expressions gives the identity.

## Worked example

Verify the identity for $f(z) = \dfrac{z^2}{z-1}$.

**Step 1.** The only finite pole is $z=1$, with $\operatorname{Res}(f,1) = \lim_{z\to1} z^2 = 1$.

**Step 2.** Expand: $\dfrac{z^2}{z-1} = z + 1 + \dfrac{1}{z-1}$, so the coefficient of $1/z$ at infinity is $-1$ in the sense that $\operatorname{Res}(f,\infty) = -(\text{coefficient of } 1/z) = -1$.

**Step 3.** Compute directly: $\dfrac{1}{w^2}f\!\left(\dfrac1w\right) = \dfrac{1}{w^2}\cdot\dfrac{1/w^2}{1/w - 1} = \dfrac{1}{w^3(1-w)}$. Since $\dfrac{1}{1-w} = 1 + w + w^2 + \cdots$, the coefficient of $w^{-1}$ in $w^{-3}(1+w+w^2+\cdots)$ is $1$, so $\operatorname{Res}(f,\infty) = -1$.

**Answer.** $1 + (-1) = 0$.

**Check.** The total is zero as required, and the residue at infinity is nonzero even though $f$ has no pole there: the point at infinity is a pole of order $1$ for $z^2/(z-1)$ after compactification.

### Common mistake

Summing the finite residues and expecting zero for a rational function. The identity only holds when the point at infinity is included; for $e^z$ there is an essential singularity there, and the statement requires a meromorphic function on the sphere.
