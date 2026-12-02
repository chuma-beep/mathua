## What a probability is

A probability model describes a random experiment before it happens. The experiment has a set of possible outcomes, called the sample space, and an event is any subset of that space. A probability is a number from 0 to 1 assigned to each event that measures how much of the long-run behaviour of the experiment the event accounts for. Repeating the experiment many times produces a relative frequency for the event, and that frequency settles near the probability; it does not have to equal it in any short run. A fair coin tossed twice can show two heads, even though the probability of heads on each toss is one half.

## The axioms and what follows from them

A probability model assigns to each event $A$ a number $P(A)$ with three properties:

1. $0 \le P(A) \le 1$ for every event $A$.
2. $P(S) = 1$ for the whole sample space $S$.
3. If $A$ and $B$ are disjoint, then $P(A \cup B) = P(A) + P(B)$.

Everything else is a consequence. Taking $B = A^c$ in the third property gives $P(A) + P(A^c) = 1$, because $A$ and $A^c$ are disjoint and fill $S$. Taking $A \subseteq B$ and writing $B$ as the disjoint union of $A$ and $B \setminus A$ gives $P(B) = P(A) + P(B \setminus A) \ge P(A)$, so a larger event cannot be less likely.

### Worked example

A worked case: one fair die has $S = \{1,2,3,4,5,6\}$ and six equally likely outcomes. The event "prime" is $\{2,3,5\}$, so its probability is $3/6 = 1/2$. The event "odd or greater than four" is $\{1,3,5\} \cup \{5,6\} = \{1,3,5,6\}$, with probability $4/6 = 2/3$. No subtraction is needed here because the two sets were merged before counting the outcomes.

## Derivation of equally likely outcomes

Suppose $S = \{s_1, \dots, s_N\}$ is finite and each outcome has the same probability $p$. The outcomes are disjoint and fill $S$, so the third axiom applied repeatedly gives

$$1 = P(S) = \sum_{i=1}^{N} P(\{s_i\}) = Np, \qquad p = \frac{1}{N}.$$

For an event $A$ with $|A|$ outcomes, the same additivity over the outcomes in $A$ gives

$$P(A) = \sum_{s \in A} \frac{1}{N} = \frac{|A|}{|S|}.$$

So counting outcomes is a way of computing probability, but only under the equal-likelihood assumption. A loaded die still has six outcomes; the formula $|A|/6$ no longer applies.

## Practice

1. A bag holds four red and six blue counters. One counter is drawn. Give the probability that it is red, and the probability that it is not red.
2. A fair die is rolled once. Find the probability of rolling a number greater than four.

Answers: (1) $4/10 = 2/5$ for red and $6/10 = 3/5$ for not red; the two sum to 1. (2) The outcomes are five and six, so $2/6 = 1/3$.
