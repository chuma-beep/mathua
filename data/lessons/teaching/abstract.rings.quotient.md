# Quotient Rings

**Quotient ring:** For an ideal $I \subseteq R$, the cosets $R/I$ form a ring under $(a+I) + (b+I) = (a+b)+I$ and similarly for multiplication. The ideal absorbs exactly the ambiguity representatives introduce.

## Worked: Z/6Z has six elements

List the cosets of $6\mathbb Z$:
1. $0 + 6\mathbb Z, 1 + 6\mathbb Z, \dots, 5 + 6\mathbb Z$: six distinct cosets.
2. $6 + 6\mathbb Z = 0 + 6\mathbb Z$: the seventh wraps back.
3. So $Z/6Z = \{0, 1, 2, 3, 4, 5\}$ with mod-6 arithmetic, nothing more.

So quotienting the integers by $n\mathbb Z$ just builds clock arithmetic.

## Worked: 2Z/4Z has two elements

Quotient even integers by multiples of 4:
1. Cosets: $2\mathbb Z$ itself (evens congruent to 0 mod 4) and $2 + 4\mathbb Z$ (evens congruent to 2 mod 4).
2. Two cosets, and doubling the non-identity one returns: $2 + 2 = 4 \in 4\mathbb Z$.
3. So $2\mathbb Z/4\mathbb Z \cong Z_2$: even the quotient of a non-unital ring by an ideal behaves.

So coset counting works uniformly, count the pieces, read off the structure.

## Ideals control quotients

Bigger ideal means fewer cosets: $Z/2Z$ has 2 elements where $Z/6Z$ has 6. The ideal is the dial setting the quotient's size.

## Theorem (The isomorphism theorems for rings)

For a ring homomorphism $\varphi : R \to S$, $\ker\varphi$ is an ideal and $R/\ker\varphi \cong \operatorname{im}\varphi$. For ideals $I \subseteq J$, $(R/I)/(J/I) \cong R/J$, and for a subring $A$ and ideal $I$, $(A+I)/I \cong A/(A \cap I)$.

## Proof

The kernel is an additive subgroup closed under multiplication by ring elements, hence an ideal, because $\varphi(ra) = \varphi(r)\varphi(a) = 0$ when $\varphi(a) = 0$. The map $r + \ker\varphi \mapsto \varphi(r)$ is well defined, a homomorphism, injective by the kernel computation and onto the image. The other two are proved by the same construction applied to the natural maps.

## Worked example

Apply the first theorem to $\varphi : \mathbb{Z} \to \mathbb{Z}_5$.

**Step 1.** $\ker\varphi = 5\mathbb{Z}$.

**Step 2.** The image is all of $\mathbb{Z}_5$.

**Step 3.** So $\mathbb{Z}/5\mathbb{Z} \cong \mathbb{Z}_5$.

**Answer.** The quotient is the field with five elements.

**Check.** The kernel is maximal, so the quotient is a field, consistent with $5$ being prime.

### Counterexample

The correspondence between ideals of the quotient and ideals of the ring containing the kernel can fail without surjectivity. Let $\varphi : \mathbb{Z} \to \mathbb{Z}[x]$ be the inclusion, which is not onto its target's ideals: the ideal $(2, x)$ of $\mathbb{Z}[x]$ does not contain the image $2\mathbb{Z}$ in a way that corresponds to an ideal of $\mathbb{Z}$ alone, and its contraction is $(2)$, which is strictly smaller than $(2,x)$. Surjectivity is what makes the lattice correspondence exact.
