# Inversions and major index

Inversions and major index belongs to discrete_math.combinatorics. This lesson separates the idea into three question families: inversion count, major index and distribution over S_n. Each section names the object, shows the computation and states how to check the result.

## Inversion count

The first family asks for inversion count. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Major index

The second family asks for major index. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Distribution over S_n

The third family asks for distribution over S_n. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood inversions and major index, not just memorised a formula.

## Theorem (partial permutations)

The number of ways to arrange $k$ chosen objects from $n$ distinct ones in order is $P(n,k)=\frac{n!}{(n-k)!}$.

## Proof

The first position admits $n$ choices, the second $n-1$, and the $k$-th admits $n-k+1$. The product rule gives $n(n-1)\cdots(n-k+1)$, which equals $n!/(n-k)!$ because the factors $n-k,\dots,1$ cancel.

## Worked example

Eight runners compete. In how many ways can the three medals be awarded?

**Step 1.** Gold: 8 choices, silver: 7, bronze: 6.

**Step 2.** $8\cdot7\cdot6=336$.

**Step 3.** Check against the formula: $P(8,3)=8!/5!=336$.

**Answer.** 336 podium orders.

**Check.** If order did not matter there would be $\binom{8}{3}=56$ sets, and each set has $3!=6$ orders; $56\cdot6=336$ agrees.

### Common mistake

Using $n^k$ for ordered selection without replacement, or forgetting to divide by $k!$ when the order genuinely does not matter.
