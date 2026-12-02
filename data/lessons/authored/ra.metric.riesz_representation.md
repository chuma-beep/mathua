# The Riesz representation theorem

The Riesz representation theorem says every bounded linear functional on a Hilbert space is given by an inner product with a unique vector.

## Representing a functional

A linear functional assigns a scalar to each vector. On finite-dimensional Euclidean space, it has the form a x plus b y. The representing vector is (a,b).

## The inner-product form

Evaluating the functional at a point is the inner product of the representing vector with that point. The components of the point weight the coefficients. The value is the dot product.

## Norm of the representative

The norm of the representing vector is the operator norm of the functional. Its square is the sum of the squared coefficients. The representative is unique.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Riesz representation theorem)

Let $H$ be a Hilbert space and $\varphi : H \to \mathbb{R}$ a bounded linear functional. Then there is a unique $y \in H$ with $\varphi(x) = \langle x, y\rangle$ for all $x$, and $\|\varphi\| = \|y\|$.

## Proof

If $\varphi = 0$ take $y = 0$. Otherwise the kernel $M = \ker\varphi$ is a closed proper subspace, so by the projection theorem there is $z \ne 0$ orthogonal to $M$. Scaling so that $\varphi(z) = 1$, every $x$ decomposes as $x = (x - \varphi(x)z) + \varphi(x)z$, and the first summand lies in $M$, so $\langle x, z\rangle = \varphi(x)\langle z,z\rangle$. Hence $\varphi(x) = \langle x, z\rangle/\|z\|^2$ and $y = z/\|z\|^2$ represents $\varphi$. Uniqueness: if $\langle x,y\rangle = \langle x,y'\rangle$ for all $x$ then $y - y'$ is orthogonal to everything, hence zero. Finally $|\varphi(x)| \le \|x\|\|y\|$ with equality at $x = y$.

## Worked example

Represent $\varphi(x) = 3x_1 - x_2$ on $\mathbb{R}^2$.

**Step 1.** Guess $y = (3,-1)$.

**Step 2.** Check $\langle x, y\rangle = 3x_1 - x_2 = \varphi(x)$.

**Step 3.** The norm is $\|y\| = \sqrt{10} \approx 3.162$.

**Answer.** $y = (3,-1)$ and $\|\varphi\| = \sqrt{10}$.

**Check.** At $x = (3,-1)/\sqrt{10}$, a unit vector, $\varphi(x) = (9+1)/\sqrt{10} = \sqrt{10}$, attaining the norm bound.

### Counterexample

The theorem is false for a Banach space that is not a Hilbert space. On $\ell^1$ the functional $\varphi(x) = \sum x_n$ is bounded with $\|\varphi\| = 1$, but no $y \in \ell^1$ represents it as $\sum x_n y_n$ for all $x$: a representing sequence would need $y_n = 1$ for every $n$, which is not in $\ell^1$. The space $\ell^\infty$ appears instead, and the duality $\ell^1{}^* = \ell^\infty$ is strictly larger than $\ell^1$.
