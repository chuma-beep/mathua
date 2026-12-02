# Total probability from a partition

The law of total probability computes the probability of an event by splitting the sample space into non-overlapping parts and adding its probability within each part, weighted by the size of that part.

## Partitioning the sample space

A partition is a collection of events that are mutually exclusive and together exhaust the sample space. Two machines partition the output if every component comes from exactly one of them. If machine A makes 60 percent of the output and machine B the rest, the parts carry probabilities 0.6 and 0.4.

## Weighting each part

The rule is \(P(E) = P(E \mid A) P(A) + P(E \mid B) P(B)\), with one term per part. Each term is the probability of reaching the part and then observing the event, the same product a tree's path uses. The weights sum to 1, which keeps the total a probability.

## A worked total

Machine A produces 60 percent of the components and 2 percent of its output is defective. Machine B produces 40 percent and 5 percent is defective. The overall defect probability is \((0.02)(0.6) + (0.05)(0.4) = 0.012 + 0.020 = 0.032\). Machine A supplies 0.012 of that total, 37.5 percent of all defects, despite its lower rate.

The law converts a question about the whole population into one question per part, which is usually the only way the answer is available.

## Worked example

Two urns are available. Urn 1 is chosen with probability $0.4$ and holds $3$ red and $7$ blue balls; urn 2 is chosen with probability $0.6$ and holds $6$ red and $4$ blue balls. A ball is drawn at random from the chosen urn.

The probability of red is

$$P(R) = P(R \mid U_1)P(U_1) + P(R \mid U_2)P(U_2) = (0.3)(0.4) + (0.6)(0.6) = 0.12 + 0.36 = 0.48.$$

The same calculation run backwards gives the posterior chance that urn 1 was used:

$$P(U_1 \mid R) = \frac{P(R \mid U_1)P(U_1)}{P(R)} = \frac{0.12}{0.48} = 0.25.$$

Seeing red lowers the chance of urn 1 from $0.4$ to $0.25$, which is reasonable because urn 2 is the redder urn.

## Derivation

Let $B_1, \dots, B_n$ be a partition: the events are disjoint and their union is the whole sample space. For any event $A$,

$$A = (A \cap B_1) \cup \cdots \cup (A \cap B_n),$$

and the pieces are disjoint because the $B_i$ are. Additivity gives

$$P(A) = \sum_{i=1}^{n} P(A \cap B_i) = \sum_{i=1}^{n} P(A \mid B_i)P(B_i),$$

using the multiplication rule on each term. The formula needs both the conditional probabilities and the weights $P(B_i)$; a conditional probability alone is not a probability of $A$. Dividing any single term by the total gives Bayes' rule, so the law of total probability is the normalising denominator behind every posterior.
