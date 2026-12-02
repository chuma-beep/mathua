# Repunits

A repunit is a number written with repeated ones. Its value is a geometric sum, and its residues explain many divisibility patterns.

## Repunits as geometric sums

The repunit R sub n is 1 plus 10 plus 10 squared up to 10 to the n minus 1. The geometric-series formula gives 10 to the n minus 1 divided by 9. The decimal form is n ones.

## Residues

Modulo m, a repunit is the geometric sum of the powers of 10. Repeated squaring or a short loop finds the residue. A repunit is divisible by 3 exactly when its digit sum n is divisible by 3.

## Digit sums

The digit sum of a repunit with n digits is n. That simple fact makes repunits useful in divisibility and digital-root questions. It also shows why repunits are never divisible by 2 or 5.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (divisibility of repunits follows the indices)

Let $R_n=(10^{n}-1)/9$ be the repunit with $n$ ones. Then $R_m\mid R_n$ if and only if $m\mid n$.

## Proof

If $n=km$ then $10^{n}-1=(10^{m})^{k}-1$ factors as $(10^{m}-1)\cdot\bigl((10^{m})^{k-1}+\cdots+1\bigr)$, and dividing both sides by $9$ gives $R_n=R_m\cdot\bigl(9\text{-multiple term}\bigr)$: more carefully, $R_n=R_m\bigl(10^{m(k-1)}+\cdots+10^{m}+1\bigr)$, a product of integers. Conversely, if $R_m\mid R_n$ write $n=qm+r$ with $0\le r<m$; then $10^{n}-1=10^{r}(10^{qm}-1)+(10^{r}-1)$, and since $R_m\mid 10^{n}-1$ and $R_m\mid 10^{qm}-1$ it follows $R_m\mid 10^{r}-1$, which is impossible for $0<r<m$ because $10^{r}-1<9R_m$. Hence $r=0$.

## Worked example

Check the pair $R_3$ and $R_6$.

**Step 1.** $R_3=111=3\cdot 37$.

**Step 2.** $R_6=111111=R_3\cdot(10^{3}+1)=111\cdot 1001$.

**Step 3.** Note $1001=7\cdot 11\cdot 13$, so $R_6=3\cdot 7\cdot 11\cdot 13\cdot 37$.

**Answer.** $R_3\mid R_6$ because $3\mid 6$, and the quotient is $1001$.

**Check.** $R_2=11$ also divides $R_6$ since $2\mid 6$, and indeed $111111/11=10101$; $R_4=1111$ does not divide $R_6$ because $4\nmid 6$.

### Common mistake

Assuming $R_m\mid R_n$ whenever $R_m<R_n$. Divisibility tracks the indices, not the sizes: $R_4=1111$ is smaller than $R_6$ but is not a divisor of it.
