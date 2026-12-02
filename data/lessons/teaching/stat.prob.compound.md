## Combining two events

A compound event is built from simpler events with the words "and" or "or". The union $A \cup B$ is the event that at least one of $A$ and $B$ occurs; the intersection $A \cap B$ is the event that both occur. Two events are mutually exclusive when they cannot occur together, so their intersection is empty. The addition rule handles unions, and it must subtract the intersection because the outcomes in both events are otherwise counted twice. For independent events, the probability of an intersection is the product of the two probabilities, but that is a separate rule with its own condition.

## Worked example

One card is drawn from a standard deck. What is the probability that it is a heart or a king?

There are $13$ hearts and $4$ kings, but the king of hearts was counted twice. The overlap is one card, so

$$P(\text{heart} \cup \text{king}) = \frac{13}{52} + \frac{4}{52} - \frac{1}{52} = \frac{16}{52} = \frac{4}{13} \approx 0.308.$$

Adding $13/52 + 4/52$ alone would double-count the king of hearts and overstate the probability by $1/52$.

## Derivation of the addition rule

Write $A \cup B$ as two disjoint pieces: the part of $A$ outside $B$, and all of $B$:

$$A \cup B = (A \cap B^c) \cup B.$$

Those two pieces are disjoint, so

$$P(A \cup B) = P(A \cap B^c) + P(B).$$

Now split $A$ itself into the part inside $B$ and the part outside:

$$P(A) = P(A \cap B) + P(A \cap B^c).$$

Substituting $P(A \cap B^c) = P(A) - P(A \cap B)$ into the previous line gives

$$P(A \cup B) = P(A) + P(B) - P(A \cap B).$$

When $A$ and $B$ are disjoint the overlap has probability zero and the rule reduces to plain addition. When one event contains the other, the rule still holds: if $A \subseteq B$, then $A \cup B = B$ and $A \cap B = A$, so the right side is $P(A) + P(B) - P(A) = P(B)$.

## Practice

1. One card is drawn from a standard deck. Find the probability that it is a spade or an ace.
2. Two fair dice are rolled. Find the probability that the sum is seven or eleven.

Answers: (1) $13/52 + 4/52 - 1/52 = 16/52 = 4/13$. (2) Six outcomes give seven and two give eleven, and the events are disjoint, so $8/36 = 2/9$.
