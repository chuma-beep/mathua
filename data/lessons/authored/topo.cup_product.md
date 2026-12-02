# The cup product

The cup product multiplies cohomology classes. It turns the direct sum of cohomology groups into a graded ring.

## Degree

The cup product of a class of degree p and a class of degree q has degree p plus q. The product is bilinear and associative. Degree is therefore additive under the cup product.

## Graded commutativity

The cup product is graded commutative. Swapping the two classes multiplies the product by minus one to the product of the degrees. The sign is trivial when either degree or the product of the degrees is even.

## Cohomology rings

The cup product gives the cohomology groups a ring structure. For complex projective n-space the ring is a truncated polynomial ring on a degree-two class. The first power that vanishes is n plus one.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

A complete answer names the relation, substitutes the quantities in the question and states the result in the language of the concept. Where a second computation is available, compare the two results before moving on.

## Theorem

**Theorem.** For a space $X$ and classes $a \in H^p(X;R)$, $b \in H^q(X;R)$ with $R$ commutative,

$$a \smile b = (-1)^{pq}\, b \smile a,$$

and the cup product is associative and distributive, making $H^*(X;R)$ a graded commutative ring with unit $1 \in H^0(X;R)$.

## Proof

Work at the cochain level with the Alexander-Whitney formula

$$(\varphi \smile \psi)(\sigma) = \varphi(\sigma \mid [v_0, \dots, v_p])\cdot \psi(\sigma \mid [v_p, \dots, v_{p+q}]),$$

where the values are multiplied in $R$. The Leibniz rule $\delta(\varphi \smile \psi) = \delta\varphi \smile \psi + (-1)^p \varphi \smile \delta\psi$ holds because the coboundary alternates over the front and back faces, which is a direct computation on the $(p+q+1)$-simplex with its faces split at $v_p$. Hence the product of cocycles is a cocycle and the product of a cocycle with a coboundary is a coboundary in the appropriate slot, so the product descends to cohomology.

Associativity is inherited from the associativity of the face restrictions. Graded commutativity follows by comparing $\varphi \smile \psi$ with $\psi \smile \varphi$ on a simplex and using the transposition of the two blocks, which introduces $(-1)^{pq}$ from the shuffle, together with commutativity of $R$.

## Worked example

Take $X = \mathbb{CP}^2$ and $R = \mathbb{Z}$.

**Step 1.** $H^*(\mathbb{CP}^2;\mathbb{Z}) = \mathbb{Z}[x]/(x^3)$ with $x \in H^2$ a generator and $x^3 = 0$.

**Step 2.** The product $x \smile x = x^2 \in H^4$ is twice a generator of $H^4 \cong \mathbb{Z}$, and $x^2 \smile x = x^3 = 0$ in $H^6 = 0$.

**Step 3.** Because $\lvert x \rvert = 2$ is even, $x \smile x = (-1)^{4} x \smile x$ imposes no sign, consistent with graded commutativity.

**Answer.** The cohomology ring is $\mathbb{Z}[x]/(x^3)$ truncated in degree $6$, and the cup product detects the nontriviality of $x^2$.

**Check.** $\mathbb{CP}^2$ has Betti numbers $1, 0, 1, 0, 1$, matching the ranks of the graded pieces of $\mathbb{Z}[x]/(x^3)$.

### Counterexample

The product is graded commutative, not commutative. On the torus $T^2$ let $a, b \in H^1(T^2;\mathbb{Z})$ be the duals of the two circle factors. Then

$$a \smile b = -\, b \smile a,$$

because $pq = 1$ is odd, and $a \smile b$ is a generator of $H^2(T^2;\mathbb{Z}) \cong \mathbb{Z}$, hence non-zero. So $a \smile b \neq b \smile a$ as cohomology classes, even though the two have the same order.
