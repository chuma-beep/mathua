## Sample spaces and events

A sample space is the set of every outcome an experiment can produce, listed once and in a form that makes the outcomes comparable. An event is a subset of that space, and its probability comes from the outcomes it contains. The listing decides the answer: if two outcomes are merged into one entry, the entries are no longer equally likely, and dividing by their total is wrong. For an experiment with stages, the sample space is the set of ordered tuples, one coordinate per stage, and its size is the product of the stage sizes. That product describes the shape of the space; it does not by itself claim that the stages are independent.

## Worked example

Two fair dice are rolled. The sample space is the set of ordered pairs

$$S = \{(i,j) : i,j \in \{1,2,3,4,5,6\}\}, \qquad |S| = 36.$$

The event "sum is seven" is $\{(1,6),(2,5),(3,4),(4,3),(5,2),(6,1)\}$, six outcomes, so its probability is $6/36 = 1/6$. The event "sum is at least ten" is $\{(4,6),(5,5),(5,6),(6,4),(6,5),(6,6)\}$, also six outcomes, so it also has probability $1/6$. The two events are disjoint.

Listing the pairs as ordered is what makes the outcomes equally likely. Treating $(1,6)$ and $(6,1)$ as one outcome would give eleven sums with unequal probabilities, and counting them as equally likely would be wrong.

## Derivation

An event is a subset of the sample space, and probability is a function on subsets that is additive over disjoint unions. For a finite sample space with equally likely outcomes, the probability of an event is its size divided by the size of the space, as the counting derivation shows.

When a random process has stages, the sample space is the Cartesian product of the stage spaces:

$$S = S_1 \times S_2 \times \cdots \times S_k, \qquad |S| = |S_1|\,|S_2|\cdots|S_k|.$$

The product rule for sizes is the multiplication principle again. Independence of the stages is a separate claim about probabilities, not about the shape of the space: the product space exists whether or not the stages influence each other, but the probability of a product event factorises only under independence.

## Practice

1. A coin is tossed twice. List the sample space and give the probability of exactly one head.
2. A bag holds one red and two blue counters. Two are drawn without replacement. List the ordered outcomes.

Answers: (1) $\{HH, HT, TH, TT\}$, so $2/4 = 1/2$. (2) $RB$, $BR$ and $BB$ in each order that the colours allow, with $RR$ impossible.
