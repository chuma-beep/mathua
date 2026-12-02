# The addition rule for probability

The addition rule gives the probability that at least one of two events occurs, by adding their probabilities and correcting for the outcomes counted twice.

## The union of two events

The union of A and B holds the outcomes in A, in B or in both. Its probability is not the sum of the two probabilities unless the events cannot both happen. One card drawn from a pack: a heart has probability \(13/52\) and a picture card has probability \(12/52\). Adding gives 25 over 52, but the three picture hearts have each been counted twice.

## Subtracting the overlap

The corrected rule is \(P(A \cup B) = P(A) + P(B) - P(A \cap B)\). The subtracted term is the intersection. For the cards the intersection holds 3, so the union has probability \((13 + 12 - 3)/52 = 22/52 = 11/26\). When the events are mutually exclusive the intersection is empty and plain addition is correct.

## A worked union

In a survey of 200 households, 120 own a car, 70 own a bicycle and 40 own both. The union is \(120 + 70 - 40 = 150\) households, so a random household owns at least one of the two with probability \(150/200 = 0.75\). Without the subtraction the count would be 190, implying only 10 own neither, when the true count is 50.

The rule is a statement about sets; drawing the two overlapping regions keeps the correction in the right place.

## Derivation of inclusion and exclusion

For two events, write $A \cup B$ as the disjoint union of $A \cap B^c$ and $B$. Then

$$P(A \cup B) = P(A \cap B^c) + P(B) = P(A) - P(A \cap B) + P(B),$$

which is the two-event rule.

For three events, apply the two-event rule twice:

$$P(A \cup B \cup C) = P(A \cup B) + P(C) - P((A \cup B) \cap C).$$

Expand the last term by distributivity,

$$(A \cup B) \cap C = (A \cap C) \cup (B \cap C),$$

and apply the two-event rule to it:

$$P((A \cup B) \cap C) = P(A \cap C) + P(B \cap C) - P(A \cap B \cap C).$$

Substituting and expanding $P(A \cup B)$ gives

$$P(A \cup B \cup C) = P(A) + P(B) + P(C) - P(A \cap B) - P(A \cap C) - P(B \cap C) + P(A \cap B \cap C).$$

The pattern alternates: add the singles, subtract the pairs, add the triples. Each outcome in exactly $m$ of the events is counted $\binom{m}{1} - \binom{m}{2} + \binom{m}{3} - \cdots = 1$ times, which is why the alternating sum is exact rather than a bound. Dropping the intersection terms leaves the union bound $P(A \cup B) \le P(A) + P(B)$, useful when the overlap is unknown.
