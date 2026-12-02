# Inner Products

**Inner product:** A symmetric positive-definite bilinear form $\langle u, v\rangle$: linear in each argument, $\langle u, v\rangle = \langle v, u\rangle$, and $\langle u, u\rangle \ge 0$ with equality only for $u = 0$. It turns a vector space into a geometry with lengths and angles.

## Worked: (1,2)·(3,4) = 11

Compute the dot product:
1. Multiply componentwise: $1 \cdot 3 = 3$ and $2 \cdot 4 = 8$.
2. Add: $3 + 8 = 11$.
3. So $(1,2)\cdot(3,4) = 11$ and $\|(3,4)\| = 5$ since $\sqrt{9+16} = 5$.

So the dot product is multiply-then-add; the norm is its square root at $u = v$.

## Worked: weighted inner product on R^2

Test $\langle u,v\rangle = 2u_1v_1 + u_2v_2$:
1. Bilinear and symmetric: clear from the formula.
2. Positive definite: $2u_1^2 + u_2^2 \ge 0$, zero only at $u = 0$.
3. So it is an inner product, positive weights keep definiteness.

So weights are allowed as long as every weight stays positive; a zero or negative weight breaks it.

## Cauchy-Schwarz

$|\langle u,v\rangle| \le \|u\|\cdot\|v\|$: the angle between vectors has a cosine in $[-1, 1]$. Every inner product space inherits this bound.

## Theorem (Cauchy–Schwarz)

For all $u,v\in\mathbb R^n$, $|u\cdot v|\le\|u\|\,\|v\|$, with equality if and only if one vector is a scalar multiple of the other.

## Proof

If $v=0$ both sides vanish. Otherwise consider $f(t)=\|u-tv\|^2=\|u\|^2-2t(u\cdot v)+t^2\|v\|^2\ge0$. This quadratic in $t$ is nonnegative everywhere, so its discriminant is at most zero: $4(u\cdot v)^2-4\|u\|^2\|v\|^2\le0$, which is the inequality. Equality forces the discriminant to vanish, hence a real root $t_0$ with $\|u-t_0v\|=0$, that is $u=t_0v$.

## Worked example

Check the inequality for $u=(1,2)$, $v=(3,-1)$.

**Step 1.** $u\cdot v=3-2=1$.

**Step 2.** $\|u\|=\sqrt5=2.2361$, $\|v\|=\sqrt{10}=3.1623$, product $7.0711$.

**Step 3.** $|1|\le7.0711$ holds, and the cosine of the angle is $1/7.0711=0.1414$, so the angle is $81.87^\circ$.

**Answer.** The bound is satisfied with a wide margin because the vectors are nearly orthogonal.

**Check.** $\cos\theta=0.1414$ and $\sin^2+\cos^2=0.98+0.02=1$ within rounding.

### Common mistake

Applying the inequality to a complex inner product without the absolute value; there $u\cdot v$ can be complex and only $|u\cdot v|\le\|u\|\|v\|$ is meaningful.
