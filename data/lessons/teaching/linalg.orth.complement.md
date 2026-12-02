# Orthogonal Complements

**Orthogonal complement:** For a subspace $U$ of an inner-product space $V$, the orthogonal complement $U^\perp$ is the set of vectors orthogonal to every vector of $U$. It is a subspace, it meets $U$ only at the zero vector, and together they span $V$.

## Vectors orthogonal to a whole subspace

Checking orthogonality to a spanning set is enough: if $v$ is orthogonal to each basis vector of $U$, it is orthogonal to every linear combination. In $\mathbb{R}^n$ this turns into a homogeneous linear system whose solutions form $U^\perp$.

## Worked: complements in R^3

1. Let $U$ be the line spanned by $(1,0,0)$.
2. A vector $(x,y,z)$ is orthogonal to it exactly when $x = 0$.
3. Those vectors form the $yz$-plane, of dimension 2.

For the plane $x + y + z = 0$, the orthogonal complement is the normal line spanned by $(1,1,1)$, of dimension 1.

## Dimension and direct sums

Every vector splits uniquely as $u + u^\perp$ with $u \in U$ and $u^\perp \in U^\perp$, so $V = U \oplus U^\perp$. Taking dimensions gives $\dim U + \dim U^\perp = \dim V$, the identity behind projection and least squares. In $\mathbb{R}^n$ the double complement returns the original subspace: $(U^\perp)^\perp = U$.

## Theorem (orthogonal decomposition)

If $W\le V$ is a subspace of a finite-dimensional inner product space, then $V=W\oplus W^\perp$: every $v$ splits uniquely as $w+w^\perp$ with $w\in W$, $w^\perp\in W^\perp$, and $\dim W+\dim W^\perp=\dim V$.

## Proof

Take an orthonormal basis $q_1,\dots,q_k$ of $W$ and set $w=\sum\langle v,q_i\rangle q_i$, $u=v-w$. Each $\langle u,q_j\rangle=\langle v,q_j\rangle-\langle v,q_j\rangle=0$, so $u\in W^\perp$ and existence holds. For uniqueness, a vector in $W\cap W^\perp$ is orthogonal to itself, hence zero. Counting dimensions in $V=W+W^\perp$ with the intersection trivial gives the dimension identity.

## Worked example

Let $W=\mathrm{span}\{(1,1,0)\}$ in $\mathbb R^3$.

**Step 1.** $W^\perp$ consists of $(x,y,z)$ with $x+y=0$, so $y=-x$ and $z$ free.

**Step 2.** A basis is $(1,-1,0)$ and $(0,0,1)$, so $\dim W^\perp=2$.

**Step 3.** Decompose $v=(3,1,5)$: $w=\frac{\langle v,(1,1,0)\rangle}{2}(1,1,0)=2(1,1,0)=(2,2,0)$.

**Answer.** $v=(2,2,0)+(1,-1,5)$ with the second summand orthogonal to $(1,1,0)$.

**Check.** $\langle(1,-1,5),(1,1,0)\rangle=1-1+0=0$ and $(2,2,0)+(1,-1,5)=(3,1,5)$.

### Common mistake

Assuming $W\cap W^\perp=\{0\}$ is automatic in any inner product space with a degenerate form. Positivity of the inner product is what forces it.
