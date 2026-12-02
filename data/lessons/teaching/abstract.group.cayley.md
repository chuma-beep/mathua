# Cayley's theorem

## Left Multiplication

Let a group act on itself by left multiplication. Each group element sends another element to a product.

The action is faithful because only the identity fixes every element.

This construction turns an abstract group into a set of permutations.

## The Symmetric Group

If the group has n elements, the permutations act on n symbols.

The image is therefore a subgroup of the symmetric group on n symbols.

The degree of the representation is the order of the group.

## What the Theorem Says

Cayley's theorem gives an embedding, not a classification.

It shows that permutation groups are universal examples of groups.

Questions usually ask for the ambient symmetric group or the size of the image.

To answer a question about Cayley's theorem, first identify the group order and then name the symmetric group on that many symbols. The image size equals the group order, so no further calculation is needed for the embedding itself.

Because the action is by left multiplication, every nonidentity element moves the identity to a different point. That single observation proves the representation is faithful and completes the embedding argument.

## Theorem (Cayley's theorem)

Every group $G$ is isomorphic to a subgroup of the symmetric group on its underlying set, so every finite group of order $n$ embeds in $S_n$.

## Proof

For each $g \in G$ let $L_g : G \to G$ be left multiplication, $L_g(x) = gx$. It is a bijection with inverse $L_{g^{-1}}$, so $L_g \in \operatorname{Sym}(G)$. The map $\varphi(g) = L_g$ is a homomorphism because $L_{gh} = L_g \circ L_h$, and it is injective because $L_g = L_h$ forces $g = L_g(e) = L_h(e) = h$. So $G \cong \operatorname{im}\varphi \le \operatorname{Sym}(G)$.

## Worked example

Embed $C_3 = \{0,1,2\}$ additively into $S_3$.

**Step 1.** Translation by $0$ is the identity.

**Step 2.** Translation by $1$ sends $(0,1,2)$ to $(1,2,0)$, which is the cycle $(0\,1\,2)$.

**Step 3.** Translation by $2$ is $(0\,2\,1)$.

**Answer.** $\operatorname{im}\varphi = \{e, (012), (021)\} = A_3$.

**Check.** The image has order $3$, matching $|C_3|$, and it is the subgroup of even permutations, which is the only subgroup of order $3$ in $S_3$.

### Counterexample

The embedding need not be onto, and the bound is sharp only for small $n$. The cyclic group $C_6$ embeds in $S_6$ by Cayley, but it also embeds in $S_5$, since it acts faithfully on five points by rotations of a pentagon plus a fixed centre. The theorem guarantees an embedding of size $n$, not the smallest possible one, and the minimal faithful degree can be much smaller.
