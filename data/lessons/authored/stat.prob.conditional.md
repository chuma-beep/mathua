# Conditional probability

## Restricting to a condition

Conditional probability is the probability of one event given that another has happened. The condition restricts attention to the part of the sample space where it holds, so every probability is recomputed within that smaller space.

Writing the condition as a division by its probability is what performs the restriction: the outcomes where the condition fails are divided out of consideration.

## The ratio of two probabilities

The conditional probability of A given B is the probability of both divided by the probability of the condition:

\[
P(A \mid B) = \frac{P(A \text{ and } B)}{P(B)}.
\]

The numerator is the part of the condition's space where A also holds, and the denominator rescales so the condition's space becomes the whole space.

## Why the order matters

Conditioning on one event is not the same as conditioning on the other: the chance of rain given that the ground is wet is not the chance the ground is wet given that it rains. The two are related by Bayes' theorem, and confusing them is the most common error in reasoning about evidence.

The conditional probability is therefore not symmetric, which is why it is written with the condition after the bar rather than as an unordered pair.

## Worked example

A class of $60$ students has $24$ taking mathematics, $15$ taking physics and $9$ taking both. A student is chosen at random from the physics class. What is the probability that the student also takes mathematics?

Restricting to the $15$ physics students, $9$ of them take mathematics, so

$$P(M \mid P) = \frac{9}{15} = 0.6.$$

Going the other way,

$$P(P \mid M) = \frac{9}{24} = 0.375.$$

The two conditional probabilities differ, and both differ from the unconditional $P(M) = 24/60 = 0.4$. Taking physics raises the chance of mathematics from $0.4$ to $0.6$, so the events are dependent.

## Derivation

Conditioning on $B$ replaces the sample space $S$ by $B$ and rescales so that the new total probability is $1$. On the restricted space, the outcomes in $A \cap B$ are exactly the outcomes of $A$ that remain, so

$$P(A \mid B) = \frac{P(A \cap B)}{P(B)}, \qquad P(B) > 0.$$

Rearranging gives the multiplication rule $P(A \cap B) = P(B)P(A \mid B)$, and iterating it gives the chain rule

$$P(A_1 \cap \cdots \cap A_n) = P(A_1)P(A_2 \mid A_1)\cdots P(A_n \mid A_1 \cap \cdots \cap A_{n-1}).$$

Conditioning on $B$ cannot change the probability of $A$ exactly when $P(A \mid B) = P(A)$, which is the product criterion for independence. The denominator $P(B) > 0$ is essential; conditioning on an impossible event is undefined, not zero.
