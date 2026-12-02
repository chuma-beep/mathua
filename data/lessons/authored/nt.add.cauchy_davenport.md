# The Cauchy-Davenport theorem

The Cauchy-Davenport theorem gives a lower bound for a sumset in a prime field. The bound is the sum of the sizes minus one, capped by the field size.

## The statement

For nonempty subsets of the integers modulo a prime p, the sumset has size at least the minimum of p and the sum of the sizes minus one.

## Sharpness

Arithmetic progressions attain the bound. When the two sets are the same interval, the sumset is the doubled interval and the bound is exact.

## The cap

When the sum of the sizes exceeds the field size, the sumset is the whole field. The cap is why the theorem is stated with a minimum.

To check your understanding, add the sizes, use an interval and exceed the field size.

Cauchy-Davenport is the model result for sumsets in prime fields, and its bound is sharp for intervals.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Cauchy–Davenport)

Let $p$ be prime and $A,B\subseteq\mathbb F_p$ non-empty. Then $|A+B|\ge\min\{p,\ |A|+|B|-1\}$.

## Proof

Induct on $|B|$. For $|B|=1$ the sumset is a translate of $A$, so $|A+B|=|A|$. For the step, suppose $|A+B|\le|A|+|B|-2<p$. Pick $b\in B$ and set $B'=B\setminus\{b\}$; by induction $|A+B'|\ge|A|+|B'|-1$. The set $A+b$ has $|A|$ elements and is not contained in $A+B'$, since otherwise $|A+B|=|A+B'|\le|A|+|B|-2<|A|+|B|-1$ contradicts the hypothesis. So there is $a\in A$ with $a+b\notin A+B'$, and $a+b$ adds a new element. Hence $|A+B|\ge|A+B'|+1\ge|A|+|B|-1$.

## Worked example

Work in $\mathbb F_7$ with $A=\{0,1,3\}$ and $B=\{0,2\}$.

**Step 1.** Form the sums: $0,1,3$ from $b=0$ and $2,3,5$ from $b=2$.

**Step 2.** Collect distinct residues: $A+B=\{0,1,2,3,5\}$, so $|A+B|=5$.

**Step 3.** The bound is $\min\{7,\,3+2-1\}=4$. Indeed $5\ge4$.

**Answer.** $|A+B|=5$.

**Check.** Note $3$ appears twice, which is why the sumset is not the full six elements one might expect. Modulo $7$ no wraparound occurred, so this is the same computation as over $\mathbb Z$.

### Common mistake

Forgetting the $\min\{p,\cdot\}$ clause. Taking $A=B=\mathbb F_p$ gives $|A+B|=p$ while $|A|+|B|-1=2p-1>p$.
