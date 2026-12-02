# Nilpotent Groups

**Nilpotent group:** $G$ is nilpotent if its upper central series reaches $G$ in finitely many steps, equivalently, it is the direct product of its Sylow subgroups. Nilpotent sits strictly between abelian and solvable.

## Worked: a group of order 8

Take $|G| = 8 = 2^3$:
1. $G$ is a 2-group: its only prime is 2.
2. Finite $p$-groups are nilpotent (nontrivial center, induct upward).
3. So every group of order 8 is nilpotent, no further analysis needed.

So prime-power order alone forces nilpotence; the Sylow structure is trivial.

## Worked: counting Sylows in order 12

A nilpotent group of order $12 = 2^2 \cdot 3$:
1. Nilpotent means every Sylow is normal, hence unique: one Sylow 2-subgroup, one Sylow 3-subgroup.
2. Two Sylow subgroups total, versus up to $3 + 4 = 7$ in a non-nilpotent group of order 12.
3. So nilpotence collapses the Sylow combinatorics to the minimum.

So uniqueness of Sylows is the usable face of nilpotence: count them, and there are exactly two.

## Strictly between

Abelian implies nilpotent (class 1: $A_3$ has class 1), nilpotent implies solvable. $S_3$ is solvable but not nilpotent, the inclusions are strict both ways.

## Theorem (Nilpotent implies a nontrivial centre, and subgroups inherit nilpotency)

If $G$ is nilpotent then $Z(G) \ne \{e\}$ for $G \ne \{e\}$, every subgroup of $G$ is nilpotent, and every quotient of $G$ is nilpotent.

## Proof

Nilpotency gives a central series $G = G_0 \trianglerighteq G_1 \trianglerighteq \cdots \trianglerighteq G_n = \{e\}$ with $[G, G_i] \le G_{i+1}$. Then $G_{n-1} \le Z(G)$ because $[G, G_{n-1}] \le G_n = \{e\}$, so the centre is nontrivial. A subgroup $H$ inherits the series $H \cap G_i$, whose successive commutators satisfy $[H, H \cap G_i] \le H \cap G_{i+1}$. Quotients inherit the images of the series.

## Worked example

Check that $D_4$ is nilpotent.

**Step 1.** $Z(D_4) = \{e, r^2\}$.

**Step 2.** $D_4/\{e,r^2\} \cong V_4$, which is abelian.

**Step 3.** So the upper central series reaches $D_4$ in two steps.

**Answer.** $D_4$ is nilpotent of class $2$.

**Check.** The lower central series is $D_4 \trianglerighteq [D_4,D_4] = \langle r^2\rangle \trianglerighteq \{e\}$, terminating in two steps, matching the class.

### Counterexample

Solvable does not imply nilpotent. $S_3$ is solvable, with derived series $S_3 \trianglerighteq A_3 \trianglerighteq \{e\}$, but $Z(S_3) = \{e\}$, so no nontrivial centre exists and $S_3$ is not nilpotent. Nilpotency is strictly stronger, and the trivial centre is the fastest way to detect the difference.
