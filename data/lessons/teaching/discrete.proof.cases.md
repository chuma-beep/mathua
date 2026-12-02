# Proof by Cases

## Splitting into Cases

A proof by cases divides the situation into possibilities that cover every outcome, proves the claim in each case and concludes that the claim always holds.

The cases must be exhaustive, and they may overlap as long as every object falls into at least one of them. A missing case leaves a gap in the proof.

A good division makes each case simpler than the original problem, often by fixing a parity, a sign or an ordering.

## Choosing the Cases

Parity gives two cases, even and odd. Residues modulo m give m cases. Sign analysis of a product of k factors gives 2 to the power k sign patterns.

The number of cases should match the structure of the claim. Too few cases hide work, and too many repeat the same argument.

State the cases explicitly before proving them so a reader can check that the list is exhaustive.

## Writing the Proof

Begin by announcing the case split, then prove each case under its own heading. Use the case assumption in the argument and avoid relying on facts that hold only in another case.

At the end, state that the cases exhaust the possibilities and therefore the claim is proved. That sentence is part of the proof, not decoration.

Proof by cases is often combined with contradiction or with a direct algebraic argument inside each case.

## Theorem (proof by exhaustion of cases)

If a statement holds under each of finitely many cases that exhaust all possibilities, then it holds always.

## Proof

Let the cases be $C_1,\dots,C_k$ with $C_1\vee\cdots\vee C_k$ a tautology from the definitions involved. Suppose each implication $C_i\to S$ has been established. For any object $x$ one of the $C_i$ holds, and then $S$ follows by the corresponding implication. Since $x$ was arbitrary, $S$ holds universally. The rule is sound because the disjunction of the cases is itself a theorem, so no object escapes all branches.

## Worked example

Prove that $n^2+n$ is even for every integer $n$.

**Step 1.** Every integer is even or odd, so the two cases exhaust $\mathbb{Z}$.

**Step 2.** If $n = 2k$ then $n^2+n = 4k^2+2k = 2(2k^2+k)$, even.

**Step 3.** If $n = 2k+1$ then $n^2+n = (4k^2+4k+1)+(2k+1) = 4k^2+6k+2 = 2(2k^2+3k+1)$, even.

**Answer.** The expression is even in both cases, hence for all integers.

**Check.** Test $n=-3$: $9-3 = 6$, even, and the odd case with $k=-2$ gives $2(8-6+1) = 6$.

### Common mistake

Leaving a case uncovered. Splitting only into positive and non-positive integers and then assuming $n>0$ in the algebra silently drops $n=0$, so the proof covers less than the claim.
