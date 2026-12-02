# Induced representations

Induced representations studies an induced representation lifts a representation from a subgroup to the whole group. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Degree of an induced representation

Degree of an induced representation starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Character at the identity

Character at the identity carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Frobenius reciprocity

Frobenius reciprocity interprets the result and checks it against the definition. Compare with a second example and state what the answer means in induced representations.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Frobenius reciprocity)

Let $H \le G$, let $W$ be a $kH$-module and $V$ a $kG$-module. Then $\operatorname{Hom}_{kG}(\operatorname{Ind}_H^G W, V) \cong \operatorname{Hom}_{kH}(W, \operatorname{Res}_H^G V)$, and on characters $\langle \operatorname{Ind}\psi, \chi\rangle_G = \langle \psi, \operatorname{Res}\chi\rangle_H$.

## Proof

Induction is the tensor product $kG \otimes_{kH} W$, and the adjunction is the standard tensor–hom adjunction: a $kG$-linear map out of $kG\otimes_{kH}W$ corresponds to a $kH$-linear map out of $W$, because $kG$ is free as a right $kH$-module. Taking dimensions of both sides and dividing by $|G|$ and $|H|$ gives the character form of the identity.

## Worked example

Induce the trivial character from $H = \{e,(12)\}$ to $S_3$ and decompose.

**Step 1.** The induced character at $g$ counts the cosets fixed by $g$: value $3$ at the identity, $1$ at a transposition, $0$ at a 3-cycle.

**Step 2.** The inner product with the trivial character is $(3 + 3 + 0)/6 = 1$.

**Step 3.** With the standard character $(2,0,-1)$ the inner product is $(6 + 0 + 0)/6 = 1$.

**Answer.** $\operatorname{Ind}_H^{S_3} 1 = 1 \oplus \text{standard}$, the permutation representation on three points.

**Check.** The dimensions add to $1 + 2 = 3$, the index of $H$ in $S_3$, as induction requires.

### Counterexample

Induction does not preserve irreducibility, and a common error is to assume it does. Inducing the trivial character of $H$ above gives a reducible 3-dimensional representation. Mackey's irreducibility criterion gives the exact condition, involving double cosets and the intersections $H \cap gHg^{-1}$, and without checking it induction can produce any mixture.
