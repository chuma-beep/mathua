# The well-ordering theorem

Every set can be well ordered. The statement is equivalent to the axiom of choice, so it is a theorem about the reach of that axiom rather than a construction anyone performs by hand.

## Well-orders

A well-order is a linear order in which every nonempty subset has a least element. The natural numbers are well ordered. The integers are not, because the set of negative integers has no least element. The interval \((0,1)\) is not well ordered either, since it has no least element at all.

## From choice to well-order

Choice supplies a selection function on the nonempty subsets of a set. Transfinite recursion uses that function to pick the next element at each stage, and the process stops only when the set is exhausted. Zorn's lemma reaches the same conclusion through a maximal chain.

## Transfinite recursion

Recursion over ordinals builds a sequence indexed by ordinals rather than integers. The pairs of natural numbers can be ordered by maximum first and sum second, so \((2,1)\) precedes \((3,1)\). Each ordinal stage appends one more element. The order type of the resulting well-order is a cardinal, and every cardinal is an initial ordinal.

The theorem converts choice into an order, and the order is what makes transfinite induction available on an arbitrary set.

## Theorem (Zermelo's well-ordering theorem)

Every set can be well ordered, that is, given a linear order in which every nonempty subset has a least element. This statement is equivalent to the axiom of choice.

## Proof

Assume choice and fix a set $A$. Consider the collection of pairs $(B, <_B)$ where $B \subseteq A$ and $<_B$ well orders $B$, ordered by extension: $(B,<_B) \preceq (C,<_C)$ when $B \subseteq C$, the orders agree on $B$, and $B$ is an initial segment of $C$. This collection is nonempty (the empty set) and every chain has an upper bound, namely the union with the induced order, which is a well order because any nonempty subset of the union lies inside one member of the chain. By Zorn's lemma there is a maximal element $(M, <_M)$. If $M \ne A$ pick $a \in A \setminus M$ and put $a$ above every element of $M$; the result is a well order of $M \cup \{a\}$ extending $<_M$, contradicting maximality. Hence $M = A$. The converse, well ordering implies choice, follows by well ordering $\bigcup_{i \in I} A_i$ and selecting the least element of each $A_i$.

## Worked example

Well order $\mathbb{N}$ and note what changes for $\mathbb{Z}$.

**Step 1.** The usual order on $\mathbb{N}$ is a well order: every nonempty subset has a least element by the well-ordering principle for naturals.

**Step 2.** The usual order on $\mathbb{Z}$ is not: the set of negative integers has no least element.

**Step 3.** A well order of $\mathbb{Z}$ exists, for instance $0, 1, -1, 2, -2, 3, -3, \ldots$, which differs from the usual order.

**Answer.** $\mathbb{Z}$ is well orderable, but not by its usual order.

**Check.** In the listed order the least element is $0$ and every nonempty subset, being a set of integers, has a member of least position in the list.

### Counterexample

The usual order on $\mathbb{R}$ is not a well order: $(0,1)$ has no least element, and neither does $\{1/n : n \ge 1\}$. This is not an accident of the ordering but a symptom of density, and any well order of $\mathbb{R}$ must therefore disagree with the usual order on every interval, which is why no explicit well order of $\mathbb{R}$ can be written down.
