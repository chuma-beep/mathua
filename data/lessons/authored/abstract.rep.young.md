# Young tableaux

Young diagrams index the irreducible representations of symmetric groups. Standard tableaux of a shape form a basis of the representation.

## Diagrams

A partition of n draws as rows of boxes, with row lengths weakly decreasing.

## Standard tableaux

A standard tableau fills the boxes with 1 to n so that rows and columns increase.

## Hook length

The hook length formula counts standard tableaux as n! divided by the product of hook lengths.

To check your understanding, draw the rows, fill the boxes and compute the hooks.

Young diagrams turn symmetric-group representations into combinatorics.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Young's rule and the symmetric group)

The irreducible complex representations of $S_n$ are indexed by partitions $\lambda$ of $n$, the Specht modules $S^\lambda$, and the multiplicity of $S^\lambda$ in the permutation module on tabloids of shape $\mu$ is the Kostka number $K_{\lambda\mu}$, the number of semistandard tableaux of shape $\lambda$ and content $\mu$.

## Proof

Specht modules are constructed inside the permutation modules by applying the Young symmetriser, which is a nonzero idempotent up to scalars, and they are irreducible because the dominance order argument shows $\operatorname{Hom}(S^\lambda, S^\mu) = 0$ for $\lambda \ne \mu$ incomparable and one-dimensional otherwise. The decomposition multiplicity follows by counting semistandard tableaux, since a basis of $\operatorname{Hom}$ is given by the tableaux of the appropriate shape and content, and these are linearly independent by the standard basis theorem.

## Worked example

Decompose the permutation representation of $S_4$ on two-element subsets.

**Step 1.** The permutation module corresponds to the partition $\mu = (2,2)$.

**Step 2.** The partitions of $4$ dominated by $(2,2)$ are $(2,2)$ and $(1,1,1,1)$, that is the trivial representation.

**Step 3.** The dimensions are $1$ for the trivial and $5$ for the other, summing to $6$.

**Answer.** The module is $S^{(2,2)} \oplus S^{(1,1,1,1)}$, of dimension $6$.

**Check.** The number of two-element subsets of a four-element set is $\binom{4}{2} = 6$, matching the dimension.

### Counterexample

The indexing by partitions does not extend to arbitrary groups, and treating Young diagrams as a general tool is a common overreach. For $A_4$ of order $12$ there are four conjugacy classes but the partition description of $S_4$ does not restrict cleanly: the two 2-dimensional irreducibles of $S_4$ become conjugate under $A_4$ and merge into one, giving three irreducibles rather than four. The theory is specific to symmetric groups, with a modified rule for alternating groups.
