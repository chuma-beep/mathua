# Schur numbers

Schur numbers belongs to discrete_math.combinatorics. This lesson separates the idea into three question families: Schur number bound, coloring and small case. Each section names the object, shows the computation and states how to check the result.

## Schur number bound

The first family asks for Schur number bound. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Coloring

The second family asks for coloring. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Small case

The third family asks for small case. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood schur numbers, not just memorised a formula.

## Theorem (Schur: distinct parts equal odd parts)

For every $n\ge1$, the number of partitions of $n$ into distinct parts equals the number of partitions of $n$ into odd parts.

## Proof

The generating function for partitions into distinct parts is $\prod_{i\ge1}(1+x^i)$, choosing whether each part $i$ appears once or not at all. Then
$$\prod_{i\ge1}(1+x^i)=\prod_{i\ge1}\frac{1-x^{2i}}{1-x^{i}}=\prod_{i\ge1}\frac{1}{1-x^{2i-1}},$$
because the numerator cancels the even-indexed factors of the denominator $\prod_i(1-x^i)$. The surviving product is exactly the generating function for partitions into odd parts, so the two counts agree coefficient by coefficient.

## Worked example

Partitions of $7$ into distinct parts.

**Step 1.** One part: $7$.

**Step 2.** Two parts: $6+1$, $5+2$, $4+3$.

**Step 3.** Three parts: $4+2+1$.

**Answer.** Five partitions: $7;\ 6+1;\ 5+2;\ 4+3;\ 4+2+1$.

**Check.** Partitions of $7$ into odd parts: $7$; $5+1+1$; $3+3+1$; $3+1+1+1+1$; $1+1+1+1+1+1+1$, again five, matching the theorem.

### Common mistake

Assuming the parts are arranged in non-increasing order is right, but assuming the bijection is "keep the large parts" is wrong: the proof is a generating-function identity, and there is no term-by-term correspondence between individual partitions.
