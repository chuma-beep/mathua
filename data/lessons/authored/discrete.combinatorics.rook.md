# Rook polynomials

Rook polynomials belongs to discrete_math.combinatorics. This lesson separates the idea into three question families: rook polynomial of a small board, forbidden positions and inclusion-exclusion count. Each section names the object, shows the computation and states how to check the result.

## Rook polynomial of a small board

The first family asks for rook polynomial of a small board. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Forbidden positions

The second family asks for forbidden positions. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Inclusion-exclusion count

The third family asks for inclusion-exclusion count. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood rook polynomials, not just memorised a formula.

## Theorem (rook polynomials count permutations avoiding a board)

Let $B$ be a set of forbidden squares in an $n\times n$ board and let $r_k$ be the number of ways to place $k$ non-attacking rooks on $B$. Then the number of permutations $\sigma$ with $\sigma(i)\ne j$ for every $(i,j)\in B$ is
$$\sum_{k=0}^{n}(-1)^k r_k\,(n-k)!.$$

## Proof

For a set $S$ of forbidden squares with no two in a row or column, the permutations containing all of $S$ number $(n-|S|)!$, since the remaining $n-|S|$ rows may be filled freely. Inclusion–exclusion over the events "$(i,j)$ is used" sums $(-1)^{|S|}(n-|S|)!$ over all such sets $S$. Grouping those sets by size, a set of size $k$ with no two sharing a row or column is exactly a placement of $k$ non-attacking rooks on $B$, so the sum becomes $\sum_k(-1)^k r_k(n-k)!$.

## Worked example

Count the permutations of $\{1,2,3\}$ with no fixed point (derangements), taking $B$ to be the diagonal.

**Step 1.** $r_0=1$: the empty placement.

**Step 2.** $r_1=3$: one rook on any of the three diagonal squares.

**Step 3.** $r_2=3$: two non-attacking rooks on the diagonal, choosing any two of the three rows.

**Step 4.** $r_3=1$: all three diagonal squares.

**Answer.** $3!-3\cdot2!+3\cdot1!-1=6-6+3-1=2$.

**Check.** The two derangements are the cycles $(123)$ and $(132)$, and the other four permutations each fix at least one point.

### Common mistake

Counting placements that share a row or column inflates $r_k$ and breaks inclusion–exclusion. The board must be reduced one square at a time, and $r_k$ refers only to non-attacking placements on the forbidden squares, not on the whole board.
