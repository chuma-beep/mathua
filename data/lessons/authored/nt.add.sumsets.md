# Sumsets

The sumset of two sets is the set of all pairwise sums. Its size measures additive structure, and small sumsets signal arithmetic progressions.

## The definition

The sumset A plus B contains every a plus b with a in A and b in B. Counting it is the basic problem of additive combinatorics.

## Intervals

For two intervals of integers, the sumset is an interval whose size is the sum of the sizes minus one. Overlap accounts for the missing one.

## Doubling

The ratio of the size of A plus A to the size of A is the doubling constant. A small doubling constant forces A to resemble a progression.

To check your understanding, form all sums, add the lengths and double the set.

Sumsets measure how much a set spreads under addition, and the doubling constant is the standard measure of that spread.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the sumset lower bound in Z)

If $A,B\subseteq\mathbb Z$ are finite and non-empty, then $|A+B|\ge |A|+|B|-1$, with equality when $A$ and $B$ are arithmetic progressions with the same difference.

## Proof

Write $A=\{a_1<\cdots<a_m\}$ and $B=\{b_1<\cdots<b_n\}$. The $m+n-1$ sums
$$a_1+b_1<a_2+b_1<\cdots<a_m+b_1<a_m+b_2<\cdots<a_m+b_n$$
are strictly increasing and all lie in $A+B$, so $|A+B|\ge m+n-1$. For progressions $A=a+d[0,m-1]$, $B=b+d[0,n-1]$ the sumset is $a+b+d[0,m+n-2]$, which has exactly $m+n-1$ elements.

## Worked example

Take $A=\{1,3,5\}$ and $B=\{0,10\}$.

**Step 1.** List the sums.

$1+0=1$, $3+0=3$, $5+0=5$, $1+10=11$, $3+10=13$, $5+10=15$.

**Step 2.** Count distinct values: $A+B=\{1,3,5,11,13,15\}$, so $|A+B|=6$.

**Step 3.** Compare with $|A|+|B|-1=3+2-1=4$. The bound holds but is not tight, because $A$ and $B$ are not progressions with a common difference.

**Answer.** $|A+B|=6\ge4$.

**Check.** The increasing chain $1<3<5<11<13<15$ is exactly the chain the proof builds: all of $A$ shifted by $b_1=0$, then all of $A$ shifted by $b_2=10$. It has $m+n-1=4$ terms and $A+B$ has two more.

### Common mistake

Assuming $|A+B|=|A|+|B|-1$ always. The bound is an inequality; equality needs the two sets to be arithmetic progressions with the same step.
