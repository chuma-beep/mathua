# The Cauchy-Schwarz inequality

Cauchy-Schwarz bounds an inner product by the product of two norms. It is the inequality behind the triangle inequality and the notion of angle in a general inner product space.

## The inner product

An inner product is linear in each argument, symmetric and positive definite. In \(\mathbb{R}^3\) take \(x = (1,2,2)\) and \(y = (2,0,1)\). Their inner product is 4, and the norms are 3 and \(\sqrt{5} \approx 2.236\).

## The inequality

The inequality states \(|\langle x,y\rangle| \le \|x\|\,\|y\|\). Here \(4 \le 3\sqrt{5} \approx 6.708\), so the bound holds with room to spare. The proof expands \(\|x - ty\|^2\) as a quadratic in \(t\) and uses its nonnegative discriminant.

## Equality and angle

Equality holds exactly when the vectors are dependent. The cosine of the angle is \(\langle x,y\rangle/(\|x\|\|y\|) \approx 0.596\), so the angle is about 53.4 degrees. For \(y = 2x\) the cosine is 1 and the inequality is an equality.

Cauchy-Schwarz converts a product of norms into a bound on the inner product, and that bound is what makes angle and distance agree in every dimension.

## Theorem (Cauchy–Schwarz inequality)

For vectors $u, v$ in an inner product space, $|\langle u, v\rangle| \le \|u\|\,\|v\|$, with equality exactly when one vector is a scalar multiple of the other.

## Proof

If $v = 0$ both sides vanish. Otherwise consider $p(t) = \|u - tv\|^2 = \|u\|^2 - 2t\langle u,v\rangle + t^2\|v\|^2 \ge 0$ for real $t$. This is a nonnegative quadratic in $t$, so its discriminant is at most zero: $4\langle u,v\rangle^2 - 4\|u\|^2\|v\|^2 \le 0$. Dividing gives the inequality. Equality forces the discriminant to vanish, hence a real root $t_0$ with $\|u - t_0 v\| = 0$, so $u = t_0 v$.

## Worked example

Verify the inequality for $u = (1,2,2)$ and $v = (0,3,4)$.

**Step 1.** $\langle u,v\rangle = 0 + 6 + 8 = 14$.

**Step 2.** $\|u\| = \sqrt{1+4+4} = 3$ and $\|v\| = \sqrt{0+9+16} = 5$.

**Step 3.** $|14| \le 3 \cdot 5 = 15$, with equality gap $15 - 14 = 1$.

**Answer.** The inequality holds strictly, and the cosine of the angle is $14/15 \approx 0.933$.

**Check.** The angle is $\arccos(0.933) \approx 0.368$ radians, small but nonzero, consistent with the vectors being nearly but not exactly parallel.

### Counterexample

The inequality is false for a symmetric bilinear form that is not positive definite. On $\mathbb{R}^2$ take $\langle u,v\rangle = u_1v_1 - u_2v_2$ and $u = v = (0,1)$. Then $\langle u,u\rangle = -1$ and the inequality would read $1 \le -1$, which is false. Positive definiteness is what makes the quadratic $p(t)$ nonnegative, and without it the discriminant argument has no content.
