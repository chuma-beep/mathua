# Derived functors

Derived functors measure the failure of a functor to be exact. Ext and Tor are the standard examples.

## Construction

Take a projective resolution, apply the functor and take homology of the resulting complex.

## Vanishing

The n-th derived functor vanishes beyond the projective dimension of the module.

## Length

A resolution of length n produces n+1 derived functors, indexed from zero.

To check your understanding, resolve the module, find the dimension and count the terms.

Derived functors turn a non-exact functor into a sequence.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Derived functors are well defined)

Let $F$ be a left exact additive functor and $M$ a module with two projective resolutions $P_\bullet$ and $Q_\bullet$. Then the homology of $F(P_\bullet)$ and $F(Q_\bullet)$ is canonically isomorphic, so the left derived functors $L_iF(M) = H_i(F(P_\bullet))$ are well defined.

## Proof

By the comparison theorem for resolutions, there is a chain map $P_\bullet \to Q_\bullet$ lifting the identity on $M$, unique up to chain homotopy. Applying $F$ gives a chain map between the complexes, and a chain homotopy is preserved by any additive functor, so the induced maps on homology are independent of the choices. Two different lifts differ by a homotopy, hence induce the same map, giving a canonical isomorphism.

## Worked example

Compute $\operatorname{Tor}_1^{\mathbb{Z}}(\mathbb{Z}/2, \mathbb{Z}/3)$.

**Step 1.** Resolve $\mathbb{Z}/2$ by $0 \to \mathbb{Z} \xrightarrow{2}\mathbb{Z} \to 0$.

**Step 2.** Tensor with $\mathbb{Z}/3$: the map becomes multiplication by $2$ on $\mathbb{Z}/3$, which is invertible.

**Step 3.** The homology at the left is the kernel of an isomorphism, hence zero.

**Answer.** $\operatorname{Tor}_1 = 0$, matching the coprimality of $2$ and $3$.

**Check.** The general formula $\operatorname{Tor}_1(\mathbb{Z}/m,\mathbb{Z}/n) \cong \mathbb{Z}/\gcd(m,n)$ gives $0$ for coprime moduli, agreeing.

### Counterexample

Derived functors depend on the side of exactness, so using the wrong resolution gives the wrong answer. For a right exact functor one must use left derived functors with projective resolutions; applying a projective resolution to a contravariant functor such as $\operatorname{Hom}(-,N)$ computes the wrong groups, and one needs an injective resolution of $N$ instead. The variance dictates the construction, and mixing them produces nonsense.
