# Power sets and counting subsets

The **power set** of \(A\), written \(\mathcal{P}(A)\), is the set of all subsets of \(A\). A set with \(n\) elements has \(2^n\) subsets, because each element is independently either in or out, and the \(n\) independent choices give \(2^n\) outcomes.

## The power set

For \(A = \{1,2,3\}\) the power set has eight members: the empty set, the three singletons, the three pairs, and \(A\) itself. The empty set and \(A\) are always members, which is why the count starts at two rather than at one.

The power set is a set whose elements are sets, and that is the first place where the distinction between a member and a subset matters: \(\{1\}\) is an element of \(\mathcal{P}(A)\), while 1 is an element of \(A\).

## Counting subsets

A subset of size \(k\) is a choice of \(k\) elements from \(n\), so the number of \(k\)-element subsets is \(\binom{n}{k}\). Summing over all \(k\) recovers the total: \(\sum_k \binom{n}{k} = 2^n\), which is the binomial theorem at \(x = y = 1\).

For a set with six elements, the number of two-element subsets is \(\binom{6}{2} = 15\). The total of 64 splits into \(1 + 6 + 15 + 20 + 15 + 6 + 1\) by subset size.

## Choosing which side to count

Some questions are easier by counting the complement. The number of subsets of an \(n\)-element set that **avoid** a fixed element \(a\) is \(2^{n-1}\), since the remaining elements are free; the number that **contain** \(a\) is the same, since the choice of \(a\) is forced and the rest are free.

So "subsets containing \(a\)" and "subsets avoiding \(a\)" are both \(2^{n-1}\), and the two counts partition the \(2^n\) subsets into equal halves. Recognising which side of a constraint is the smaller count is the same move as counting by complement, one level up.

## Theorem (the power set has $2^n$ elements)

If $|A| = n$ then $|\mathcal{P}(A)| = 2^n$.

## Proof

Induct on $n$. For $n=0$, $A=\varnothing$ and $\mathcal{P}(A) = \{\varnothing\}$, one subset. For the step, fix $a\in A$ and put $A' = A\setminus\{a\}$ with $|A'| = n$. Every subset of $A$ either omits $a$, and is then a subset of $A'$, or contains $a$, and is then $\{a\}\cup S$ for a unique $S\subseteq A'$. The two families are disjoint and each has $|\mathcal{P}(A')| = 2^n$ members by induction, so $|\mathcal{P}(A)| = 2\cdot 2^n = 2^{n+1}$. Equivalently, each element is independently in or out, giving $2$ choices $n$ times.

## Worked example

Let $A = \{1,2,3,4\}$.

**Step 1.** Count the subsets by size: $\binom40 = 1$, $\binom41 = 4$, $\binom42 = 6$, $\binom43 = 4$, $\binom44 = 1$.

**Step 2.** Add: $1+4+6+4+1 = 16$.

**Answer.** $|\mathcal{P}(A)| = 16 = 2^4$.

**Check.** The binomial theorem at $x=y=1$ gives $\sum_k \binom nk = 2^n$, which reproduces the same total.

### Common mistake

Writing $2n$ instead of $2^n$. For $n=4$ that gives $8$, but the subsets of size two alone already number six.
