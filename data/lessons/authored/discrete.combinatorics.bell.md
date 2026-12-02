# Bell numbers

## Partitions of a set

The Bell number \(B(n)\) counts all the ways to split \(n\) distinct items into non-empty groups, with no fixed number of groups and the groups unlabelled. For three items the partitions are one group of three and the three ways to make a pair plus a single, giving \(B(3) = 5\).

The sequence begins \(1, 2, 5, 15, 52, 203, 877\) for \(n = 1, 2, \ldots\).

## Summing the Stirling numbers

\(B(n)\) is the sum of \(S(n,k)\) over every \(k\) from 1 to \(n\), because a partition has some number of blocks and the Stirling number counts the partitions with exactly that many. There is no closed form and no recurrence in a single previous value, so the numbers are usually tabulated.

## Why it grows so fast

The Bell numbers grow faster than exponentially but slower than factorially: by \(n = 8\) there are already 4140 partitions of a set of eight items. That growth is what makes them the natural count for questions about grouping, clustering and equivalence relations, since a partition of a set and an equivalence relation on it are the same object.

## Theorem (Bell numbers satisfy a binomial recurrence)

Let $B_n$ be the number of partitions of a set with $n$ elements. Then $B_0=1$ and for $n\ge 0$
$$B_{n+1}=\sum_{k=0}^{n}\binom{n}{k}B_k .$$

## Proof

Fix a set $S$ with $n+1$ elements and a distinguished element $x\in S$. In a partition of $S$, the block containing $x$ has the form $\{x\}\cup T$ for some $T\subseteq S\setminus\{x\}$; suppose $|T|=k$. Choosing $T$ can be done in $\binom{n}{k}$ ways, and the remaining $n-k$ elements can then be partitioned arbitrarily in $B_{n-k}$ ways. Summing over $k$ and reindexing $j=n-k$,
$$B_{n+1}=\sum_{k=0}^{n}\binom{n}{k}B_{n-k}=\sum_{j=0}^{n}\binom{n}{j}B_j .$$

## Worked example

Find $B_4$ from the recurrence.

**Step 1.** Starting values: $B_0=1$, $B_1=1$.

**Step 2.** $B_2=\binom{1}{0}B_0+\binom{1}{1}B_1=1+1=2$.

**Step 3.** $B_3=\binom{2}{0}B_0+\binom{2}{1}B_1+\binom{2}{2}B_2=1+2+2=5$.

**Step 4.** $B_4=\binom{3}{0}B_0+\binom{3}{1}B_1+\binom{3}{2}B_2+\binom{3}{3}B_3=1+3+6+5=15$.

**Answer.** $B_4=15$ partitions.

**Check.** Direct enumeration of the 15 partitions of $\{1,2,3,4\}$: one block (1), two blocks ($7$), three blocks ($6$), four blocks (1), total $1+7+6+1=15$.

### Common mistake

Using $\binom{n+1}{k}$ instead of $\binom{n}{k}$ in the recurrence, which counts the distinguished element twice and produces $52$ instead of $15$ at $n=4$.
