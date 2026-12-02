# Solvability by radicals

## Radical Expressions

A polynomial is solvable by radicals when its roots can be built from the coefficients using field operations and root extraction.

Galois theory turns this into a property of the Galois group.

The group must be solvable for such a formula to exist.

## The Quintic

The general polynomial of degree n has Galois group the symmetric group on n symbols.

The symmetric group is solvable up to degree four and not solvable from degree five.

That failure is why there is no general radical formula for the quintic.

## Degree Is Not the Whole Story

Special polynomials of high degree can still be solvable.

The criterion depends on the particular Galois group.

A common question asks for the largest degree covered by the general formula.

Solvability depends on the Galois group rather than on the degree alone. Compute or identify the group first, then test solvability. A group with a composition series of abelian factors is solvable while a simple nonabelian factor blocks a radical formula.

## Theorem (Solvability by radicals and the Galois group)

Let $f \in K[x]$ have splitting field $L$ over a field $K$ of characteristic $0$. Then $f$ is solvable by radicals if and only if $\operatorname{Gal}(L/K)$ is a solvable group.

## Proof

If $L$ is obtained by a tower of radical extensions $K = K_0 \subseteq K_1 \subseteq \cdots \subseteq K_m$ with $K_{i+1} = K_i(\sqrt[n_i]{a_i})$, then adjoining roots of unity keeps the group solvable, and each radical step has a cyclic Galois group because the ratio of two roots of $x^{n} - a$ is a root of unity. A tower of cyclic extensions gives a subnormal series with cyclic, hence abelian, factors, so the Galois group is solvable. Conversely, if the group is solvable, its derived series gives a tower of cyclic Galois subextensions, each of which is a Kummer extension after adjoining roots of unity, and the primitive element theorem reconstructs $L$ as a radical tower.

## Worked example

Show that a general quartic is solvable by radicals.

**Step 1.** The Galois group of a quartic is a subgroup of $S_4$.

**Step 2.** $S_4$ is solvable, with series $S_4 \trianglerighteq A_4 \trianglerighteq V \trianglerighteq \{e\}$.

**Step 3.** Every subgroup of a solvable group is solvable.

**Answer.** Quartic equations are solvable by radicals, and the Ferrari method realises a specific tower.

**Check.** The composition factors are $C_2$, $C_3$, $C_2\times C_2$, all abelian of prime or prime-squared order, consistent with solvability.

### Counterexample

The quintic is not solvable by radicals, and the obstruction is simplicity of $A_5$. A general quintic has Galois group $S_5$, whose composition factor $A_5$ is simple nonabelian, so no tower of abelian extensions can reach the splitting field. Specific quintics such as $x^5 - x - 1$ exhibit this, and their roots cannot be expressed using radicals alone.
