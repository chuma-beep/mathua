# Center of a Group

**Center:** The center $Z(G)$ is the set of elements of $G$ that commute with every element: $Z(G) = \{g \in G : gx = xg \text{ for all } x \in G\}$.

## The set of elements that commute with everything

Being central is a condition on one element against the whole group: $g$ is central exactly when $gx = xg$ holds for every $x$. The identity is always central, and a group is abelian exactly when $Z(G) = G$. A nonabelian group with $Z(G) = \{e\}$ is called centerless, and that is the typical case.

## Worked: the center of D_4

The dihedral group $D_4$ has rotations $e, r, r^2, r^3$ and reflections $s, sr, sr^2, sr^3$.

1. The half-turn $r^2$ commutes with every rotation and with every reflection, so $r^2 \in Z(D_4)$.
2. A reflection $s$ does not commute with $r$, because $sr = r^{-1}s \neq rs$.
3. The rotations $r$ and $r^3$ also fail to commute with $s$.

So $Z(D_4) = \{e, r^2\}$ has order 2, even though $D_4$ has order 8.

## The center is normal

For any $g$ and any $z \in Z(G)$, $gzg^{-1} = zgg^{-1} = z$, so conjugation fixes every central element. Therefore $Z(G)$ is a normal subgroup. The quotient $G/Z(G)$ measures how far $G$ is from abelian: it is trivial exactly when $G$ is abelian, and it is the group the inner automorphisms are isomorphic to.

## Theorem (The centre is a normal subgroup)

$Z(G) = \{z \in G : zg = gz \text{ for all } g\}$ is an abelian normal subgroup of $G$, and $G/Z(G)$ is cyclic if and only if $G$ is abelian.

## Proof

$Z(G)$ contains $e$, and if $z, w$ centralise everything then $zw^{-1}$ does too, so it is a subgroup. It is normal because $gzg^{-1} = zgg^{-1} = z$ for $z \in Z(G)$. If $G/Z(G) = \langle gZ(G)\rangle$ then every element is $g^k z$ with $z$ central, and two such elements commute, so $G$ is abelian, in which case $Z(G) = G$ and the quotient is trivial and cyclic.

## Worked example

Compute the centre of $D_4$.

**Step 1.** Rotations commute with rotations; $s r^k = r^{-k}s$, so $r^k$ is central only if $r^k = r^{-k}$, that is $r^{2k} = e$, giving $k \in \{0, 2\}$.

**Step 2.** A reflection $r^k s$ is never central, since it conjugates $r$ to $r^{-1} \ne r$.

**Step 3.** Hence $Z(D_4) = \{e, r^2\}$.

**Answer.** $Z(D_4)$ has order $2$ and $D_4/Z(D_4) \cong V_4$, not cyclic, consistent with $D_4$ being nonabelian.

**Check.** $r^2$ is the half-turn, which commutes with every symmetry of the square, while a reflection does not commute with a rotation, confirming the computation.

### Counterexample

A subgroup can be abelian and normal without being central. In $D_4$ the subgroup $N = \{e, s, r^2, r^2s\}$ is normal, since it is the preimage of a subgroup of the abelian quotient $D_4/\langle r^2\rangle$, and it is abelian, as every nonidentity element has order $2$. But $s$ is not central: $rs = sr^{-1} \ne sr$. Central means commuting with everything, not merely commuting inside a normal subgroup.
