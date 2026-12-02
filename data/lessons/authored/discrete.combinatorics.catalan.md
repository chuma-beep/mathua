# Catalan numbers

## Balanced parentheses

A string of parentheses is **balanced** when every prefix has at least as many opening brackets as closing ones, and the whole string has equally many. With 3 pairs there are \(\binom{6}{3} = 20\) strings in total, and only 5 of them are balanced.

That count is the third Catalan number, and the sequence begins \(1, 1, 2, 5, 14, 42, 132, 429\) for \(n = 0, 1, 2, \ldots\).

## The recurrence

The Catalan number \(C_n\) counts the balanced strings of \(n\) pairs and satisfies

\[C_{n+1} = \sum_{i=0}^{n} C_i\, C_{n-i},\]

with \(C_0 = 1\). The sum splits a balanced string at the bracket that closes its first opening bracket: what lies inside is a balanced string, and what follows it is another, which is why the product of two Catalan numbers appears under the sum.

A closed form is

\[C_n = \frac{1}{n+1}\binom{2n}{n}.\]

The division by \(n+1\) is exact for every \(n\), so the closed form computes an integer even though it is written as a fraction.

## Where they appear

Many problems that look unrelated share this count, because each one can be cut at a first return the way the parentheses are cut. Triangulations of a convex polygon with \(n+2\) sides, full binary trees with \(n+1\) leaves, monotone paths that do not cross the diagonal, and the ways to bracket a product of \(n+1\) factors are all \(C_n\).

Recognizing one of these shapes is the practical skill: the count itself is one formula, and choosing the formula is the work.

## Theorem (Catalan numbers count Dyck paths)

The number of lattice paths from $(0,0)$ to $(n,n)$ that never rise above the diagonal, using steps $(1,0)$ and $(0,1)$, is the Catalan number
$$C_n=\frac{1}{n+1}\binom{2n}{n}.$$

## Proof

There are $\binom{2n}{n}$ paths in total. Call a path **bad** if it touches the line $y=x+1$. For a bad path, let $t$ be the first time it reaches that line and reflect the remainder of the path in $y=x+1$. The reflected path ends at $(n-1,n+1)$, and the map is a bijection between bad paths and all paths from $(0,0)$ to $(n-1,n+1)$, of which there are $\binom{2n}{n-1}$. Hence
$$C_n=\binom{2n}{n}-\binom{2n}{n-1}=\binom{2n}{n}\left(1-\frac{n}{n+1}\right)=\frac{1}{n+1}\binom{2n}{n}.$$

## Worked example

Count the Dyck paths with $n=4$.

**Step 1.** Compute $\binom{8}{4}=70$.

**Step 2.** Compute the bad-path count $\binom{8}{3}=56$.

**Step 3.** Subtract: $70-56=14$.

**Answer.** $C_4=14$ valid paths.

**Check.** The formula gives $\frac{1}{5}\binom{8}{4}=\frac{70}{5}=14$, and the sequence $C_0,C_1,C_2,C_3,C_4=1,1,2,5,14$ is the known start of the Catalan numbers.

### Common mistake

Subtracting $\binom{2n}{n-1}$ from the wrong total, or forgetting the division by $n+1$. For $n=4$ the total 70 and the bad count 56 differ by exactly 14; dividing 70 by 5 also gives 14, and using both at once gives the wrong answer $\frac{14}{5}$.
