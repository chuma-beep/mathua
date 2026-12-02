# Group Automorphisms

**Automorphism:** An automorphism of a group $G$ is an isomorphism from $G$ to itself. The automorphisms form a group $\operatorname{Aut}(G)$ under composition, with the identity map as unit.

## Structure-preserving bijections

An automorphism must be a bijection and satisfy $\varphi(xy) = \varphi(x)\varphi(y)$. It sends the identity to the identity and preserves the order of every element, so it permutes the elements of each order among themselves. That constraint is what keeps $\operatorname{Aut}(G)$ from being all of the symmetric group on the elements.

## Worked: Aut(Z_5) has four elements

A homomorphism from $Z_5$ is fixed by the image of the generator 1.

1. If $\varphi(1) = k$, then $\varphi(n) = nk \bmod 5$.
2. For $\varphi$ to be bijective, $k$ must generate $Z_5$, so $k \in \{1, 2, 3, 4\}$.
3. Multiplication by each of those four values is bijective.

So $\operatorname{Aut}(Z_5)$ has $4 = \varphi(5)$ elements. More generally $\operatorname{Aut}(Z_n)$ has $\varphi(n)$ elements, isomorphic to the unit group $(Z/nZ)^\times$.

## Inner automorphisms

Conjugation by a fixed element, $\iota_g(x) = gxg^{-1}$, is always an automorphism, called inner. The map $g \mapsto \iota_g$ is a homomorphism from $G$ to $\operatorname{Aut}(G)$ whose kernel is $Z(G)$, so the inner automorphisms form a subgroup isomorphic to $G/Z(G)$, and that subgroup is normal in $\operatorname{Aut}(G)$.

## Theorem (The automorphism group and inner automorphisms)

The set $\operatorname{Aut}(G)$ of isomorphisms $G \to G$ is a group under composition. The inner automorphisms $\operatorname{Inn}(G) = \{c_g : x \mapsto gxg^{-1}\}$ form a normal subgroup, and $\operatorname{Inn}(G) \cong G/Z(G)$.

## Proof

Composition of bijective homomorphisms is a bijective homomorphism with inverse a bijective homomorphism, so $\operatorname{Aut}(G)$ is a group. The map $g \mapsto c_g$ is a homomorphism because $c_g \circ c_h = c_{gh}$, and its kernel is exactly $Z(G)$, so the first isomorphism theorem gives $\operatorname{Inn}(G) \cong G/Z(G)$. Normality holds because $\varphi c_g \varphi^{-1} = c_{\varphi(g)}$ for any automorphism $\varphi$.

## Worked example

Compute $\operatorname{Aut}(C_n)$.

**Step 1.** An automorphism sends a generator $g$ to $g^k$ with $\gcd(k,n) = 1$.

**Step 2.** Conversely each such $k$ defines an automorphism.

**Step 3.** So $\operatorname{Aut}(C_n) \cong (\mathbb{Z}/n\mathbb{Z})^{\times}$.

**Answer.** $|\operatorname{Aut}(C_{12})| = \varphi(12) = 4$, with units $\{1,5,7,11\}$.

**Check.** The four units are exactly the residues coprime to $12$, and they form a group under multiplication modulo $12$, isomorphic to $V_4$.

### Counterexample

Not every automorphism is inner. For $C_3 \times C_3$ the map $(a,b) \mapsto (a, ab)$ is an automorphism, but every inner automorphism is trivial because the group is abelian, so $\operatorname{Inn}$ is trivial while $\operatorname{Aut} \cong GL_2(\mathbb{F}_3)$ has order $48$. Inner automorphisms measure nonabelianness, not the full symmetry of the group.
