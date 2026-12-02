# Inclusion-Exclusion

**Inclusion-exclusion:** For two events, $P(A \cup B) = P(A) + P(B) - P(A \cap B)$.

## Counting the overlap twice

Adding $P(A)$ and $P(B)$ counts the outcomes in both events twice. Subtracting the probability of the intersection removes the extra copy and leaves exactly the probability of the union. This is the probability form of the counting identity $|A \cup B| = |A| + |B| - |A \cap B|$, and with equally likely outcomes the two are the same statement.

## Worked: two events

Suppose a sample space has one hundred equally likely outcomes, event $A$ has forty of them, event $B$ has thirty, and their intersection has ten. The union then has $40 + 30 - 10 = 60$ outcomes, so $P(A \cup B) = 60/100 = 0.6$. Checking against the complement is a useful habit: the union misses $100 - 60 = 40$ outcomes, which is the complement of $A \cup B$.

## Three events and beyond

For three events the identity is $P(A \cup B \cup C) = \sum P(\text{singles}) - \sum P(\text{pairs}) + P(A \cap B \cap C)$, with the signs alternating. In general a union of $n$ events is the alternating sum over all nonempty subcollections. The same identity gives the union bound: dropping the negative terms leaves $P(\bigcup A_i) \le \sum P(A_i)$.

## Theorem (inclusion-exclusion for three events)

$P(A\cup B\cup C)=P(A)+P(B)+P(C)-P(A\cap B)-P(A\cap C)-P(B\cap C)+P(A\cap B\cap C)$, and in general the alternating sum over all intersections.

## Proof

Induction on the number of events using the two-event case $P(A\cup B)=P(A)+P(B)-P(A\cap B)$, itself proved by writing $A\cup B$ as the disjoint union $A\cup(B\setminus A)$. Applying the two-event formula to $A\cup B$ and $C$ and expanding the intersections reproduces the three-term identity, and the general case follows the same way because each element of the union is counted once by the binomial identity $\sum_{k\ge1}(-1)^{k+1}\binom mk=1$.

## Worked example

In a class of 40 students, 20 take maths, 15 take physics, 12 take chemistry, 8 take maths and physics, 6 maths and chemistry, 5 physics and chemistry, and 3 take all three.

**Step 1.** $20+15+12=47$.

**Step 2.** $8+6+5=19$.

**Step 3.** $47-19+3=31$ take at least one subject, so 9 take none.

**Answer.** 31 take at least one subject and 9 take none.

**Check.** $31/40=0.775$ and $9/40=0.225$ sum to 1; the triple intersection is added back once because it was counted three times and subtracted three times.

### Common mistake

subtracting the pairwise intersections and forgetting to add the triple intersection, which undercounts and gives 28 instead of 31.
