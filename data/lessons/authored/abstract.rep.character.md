# Characters of group representations

Characters of group representations studies a character records the trace of every group element in a representation. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Character at the identity

Character at the identity starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Direct sums

Direct sums carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Orthogonality

Orthogonality interprets the result and checks it against the definition. Compare with a second example and state what the answer means in characters of group representations.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Characters are class functions and determine representations)

The character $\chi_V(g) = \operatorname{tr}\rho(g)$ is constant on conjugacy classes, satisfies $\chi_V(e) = \dim V$, and $\chi_V(g^{-1}) = \overline{\chi_V(g)}$ over $\mathbb{C}$. Over $\mathbb{C}$, two representations are isomorphic exactly when their characters agree.

## Proof

$\operatorname{tr}(AB) = \operatorname{tr}(BA)$ gives $\chi(hgh^{-1}) = \chi(g)$, and the trace of the identity is the dimension. Eigenvalues of $\rho(g)$ are roots of unity because $g$ has finite order, so the inverse's eigenvalues are the conjugates. Characters determine the decomposition because the multiplicity of an irreducible $S$ in $V$ equals $\langle\chi_V, \chi_S\rangle$, and those inner products are recoverable from $\chi_V$ alone.

## Worked example

Compute the character table entry for the 2-dimensional representation of $S_3$.

**Step 1.** The standard representation on $\{(x_1,x_2,x_3) : \sum x_i = 0\}$ is 2-dimensional.

**Step 2.** On the identity the trace is $2$; on a transposition, which swaps two coordinates and fixes one, the eigenvalues are $1$ and $-1$, so the trace is $0$; on a 3-cycle the trace is $-1$.

**Step 3.** So $\chi = (2, 0, -1)$ on classes of sizes $1, 3, 2$.

**Answer.** $\chi$ is irreducible, with $\langle\chi,\chi\rangle = (4 + 0 + 2)/6 = 1$.

**Check.** The norm is $1$, which by the orthogonality relations means the representation is irreducible, matching the standard 2-dimensional one.

### Counterexample

Characters need not be real-valued, and a real character does not mean the representation is realisable over $\mathbb{R}$. The 1-dimensional character $g \mapsto \omega$ for $\omega = e^{2\pi i/3}$ has complex values, while the 2-dimensional irreducible of $C_3$ has real character but is not definable over $\mathbb{R}$ in some groups. The Frobenius–Schur indicator distinguishes the cases, and the character alone does not.
