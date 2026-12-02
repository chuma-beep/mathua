# The Multiplication Rule

**Multiplication rule:** For events with $P(A)$ positive, $P(A \cap B) = P(A) \cdot P(B \mid A)$.

## Conditioning step by step

The conditional probability $P(B \mid A)$ rescales the probability of $B$ by restricting attention to the outcomes in $A$. Multiplying back by $P(A)$ restores the correct scale and returns the joint probability. This is the definition of conditional probability read in reverse, and it is the first step of every chain-rule calculation on a tree of events.

## Worked: drawing without replacement

A bag has twenty marbles, ten of them red. Of the red marbles, six are large. Drawing one marble at random, the chance it is red is $10/20$, and given that it is red the chance it is also large is $6/10$. The multiplication rule gives $P(\text{red and large}) = (10/20)(6/10) = 6/20 = 0.3$, which is simply the six large red marbles out of twenty.

## The chain rule

For a list of events the rule extends to $P(A \cap B \cap C) = P(A)P(B \mid A)P(C \mid A \cap B)$. Each factor conditions on everything before it, so the product telescopes to the probability of the intersection. The chain rule is what lets a model factor a complicated joint distribution into a sequence of simpler conditional pieces, one decision at a time.

## Theorem (the multiplication rule)

$P(A\cap B)=P(A\mid B)P(B)=P(B\mid A)P(A)$, and for a sequence $P(A_1\cap\cdots\cap A_n)=P(A_1)P(A_2\mid A_1)\cdots P(A_n\mid A_1\cap\cdots\cap A_{n-1})$.

## Proof

The two-event form is the definition of conditional probability rearranged. For the chain, apply the two-event rule repeatedly to $A_1\cap\cdots\cap A_n=(A_1\cap\cdots\cap A_{n-1})\cap A_n$, whose probability is $P(A_1\cap\cdots\cap A_{n-1})$ times the conditional probability of $A_n$ given the earlier events; induction gives the product.

## Worked example

An urn holds 3 red and 2 blue balls. Draw three without replacement; find the probability of red then red then blue.

**Step 1.** $P(R_1)=3/5$.

**Step 2.** $P(R_2\mid R_1)=2/4=0.5$.

**Step 3.** $P(B_3\mid R_1R_2)=2/3$.

**Step 4.** Product: $0.6\cdot0.5\cdot0.6667=0.2$.

**Answer.** $0.2$, that is $1/5$.

**Check.** Counting ordered draws, the favourable orders number $3\cdot2\cdot2=12$ out of $5\cdot4\cdot3=60$ equally likely ones, and $12/60=0.2$.

### Common mistake

using $2/5$ for the third draw. The denominator shrinks after each draw, and keeping it fixed describes sampling with replacement.
