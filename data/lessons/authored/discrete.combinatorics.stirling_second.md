# Stirling numbers of the second kind

## Partitions into blocks

The Stirling number of the second kind \(S(m,n)\) counts the ways to split a set of \(m\) distinct items into exactly \(n\) non-empty groups, where the groups are not labelled. Splitting three items into two groups gives \(S(3,2) = 3\).

The groups being unlabelled is the only difference from counting onto functions: an onto function to \(n\) images labels them by which image is hit.

## The recurrence

Every partition of \(m\) items into \(n\) blocks either puts the last item in a block by itself or adds it to one of the existing blocks:

\[S(m,n) = S(m-1,n-1) + n\,S(m-1,n).\]

The seeds are \(S(m,1) = 1\) and \(S(m,m) = 1\), and the recurrence computes every value with integers alone.

## Relation to onto functions

Labelling the \(n\) blocks can be done in \(n!\) ways, so the number of onto functions is \(n!\,S(m,n)\), which is another way to write the inclusion-exclusion sum of the previous concept. The two formulas agree because they count the same objects with the labels kept and dropped.

## Theorem (Stirling recurrence)

The Stirling number of the second kind $S(n,k)$, counting partitions of an $n$-element set into $k$ non-empty blocks, satisfies
$$S(n,k)=k\,S(n-1,k)+S(n-1,k-1),\qquad S(0,0)=1 .$$

## Proof

Fix an element $x$ of the $n$-element set. A partition into $k$ blocks either puts $x$ alone in a block, leaving a partition of the other $n-1$ elements into $k-1$ blocks ($S(n-1,k-1)$ ways), or places $x$ into one of the $k$ existing blocks of a partition of the other elements into $k$ blocks. In the second case the number of choices is $k$ times the number of such partitions, giving $kS(n-1,k)$. The two cases are disjoint and exhaustive.

## Worked example

Compute $S(4,2)$ and $S(5,3)$.

**Step 1.** $S(1,1)=1$, $S(2,1)=1$, $S(2,2)=1$.

**Step 2.** $S(3,2)=2S(2,2)+S(2,1)=2+1=3$.

**Step 3.** $S(4,2)=2S(3,2)+S(3,1)=2\cdot 3+1=7$.

**Step 4.** $S(3,3)=1$, $S(4,3)=3S(3,3)+S(3,2)=3+3=6$.

**Step 5.** $S(5,3)=3S(4,3)+S(4,2)=18+7=25$.

**Answer.** $S(4,2)=7$ and $S(5,3)=25$.

**Check.** The seven partitions of $\{1,2,3,4\}$ into two blocks: $1|234$, $2|134$, $3|124$, $4|123$, $12|34$, $13|24$, $14|23$.

### Common mistake

Using $S(n,k)=kS(n-1,k-1)$, which drops the case where the new element joins an existing block and gives $S(4,2)=2$ instead of 7.
