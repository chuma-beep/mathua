# Hilbert spaces

A Hilbert space is a complete inner-product space. The inner product supplies angles, orthogonality and Parseval's identity.

## Inner product

The inner product of two vectors is the sum of the products of corresponding components. It is symmetric and linear in each argument. Its square is bounded by the product of the squared norms.

## Orthogonality

Two vectors are orthogonal when their inner product is zero. Orthogonal vectors satisfy the Pythagorean identity. A basis of orthogonal vectors simplifies every computation.

## Finite Parseval

For an orthonormal basis, the squared norm of a vector is the sum of the squares of its coordinates. This is Parseval's identity in finite dimensions. The identity is the Pythagorean theorem for the basis.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (The parallelogram law characterises inner product norms)

A norm $\|\cdot\|$ on a real vector space comes from an inner product if and only if it satisfies $\|x + y\|^2 + \|x - y\|^2 = 2\|x\|^2 + 2\|y\|^2$ for all $x, y$. In that case $\langle x,y\rangle = \frac14\left(\|x+y\|^2 - \|x-y\|^2\right)$.

## Proof

If the norm comes from an inner product, expanding both squares gives the identity. Conversely, define $\langle x,y\rangle$ by the displayed formula; the parallelogram law makes it additive in each argument (one checks $\langle x+z, y\rangle = \langle x,y\rangle + \langle z,y\rangle$ by expanding the four norms and applying the law to $x+z$ and $y$), symmetric by construction, and $\langle x,x\rangle = \|x\|^2$ follows from the formula with $y = x$. Positive definiteness and homogeneity follow from the norm axioms.

## Worked example

Recover the inner product on $\mathbb{R}^2$ from its Euclidean norm.

**Step 1.** Take $x = (3,4)$ and $y = (1,0)$.

**Step 2.** $\|x+y\|^2 = 32$ and $\|x-y\|^2 = 20$.

**Step 3.** $\langle x,y\rangle = (32 - 20)/4 = 3$.

**Answer.** The polarisation formula returns $3$, which is $3\cdot1 + 4\cdot0$.

**Check.** $\|x\|^2 = 25$, $\|y\|^2 = 1$, and $25 + 1 = 26 = 18 + 8$, matching $2\|x\|^2 + 2\|y\|^2$ after the same expansion.

### Counterexample

The $\ell^\infty$ norm on $\mathbb{R}^2$ fails the law. Take $x = (1,0)$ and $y = (0,1)$: then $\|x+y\|_\infty = 1$ and $\|x-y\|_\infty = 1$, so the left side is $2$, while the right side is $2\cdot1 + 2\cdot1 = 4$. The same computation rules out $\ell^1$, and both spaces are therefore normed but not inner product spaces.
