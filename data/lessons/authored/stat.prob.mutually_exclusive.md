# Mutually exclusive events

Two events are mutually exclusive when they cannot happen at the same time. The definition is about the intersection, not about the probabilities of the separate events. A coin cannot land heads and tails on one toss, so those two outcomes are mutually exclusive. A card can be a heart and a face card at once, so those two events are not.

## Disjoint events

The intersection of mutually exclusive events is empty, which gives the probability statement

\[
P(A \text{ and } B) = 0.
\]

That single equation is the test. If the joint probability is zero, the events are disjoint. If it is positive, they overlap and are not mutually exclusive, however small the overlap happens to be.

Disjointness is a property of the events themselves, while the probability of zero is a consequence. In a continuous model a single point can have probability zero without being impossible, so the probability statement is the operational definition in this course. The distinction matters in measure theory, but not in the finite settings used here.

## The addition rule

For mutually exclusive events the general addition rule simplifies to

\[
P(A \text{ or } B) = P(A) + P(B).
\]

The general rule subtracts the intersection, and that term vanishes when the events are disjoint. If a question supplies the two marginals and the union, the test is to compare the union with the sum. Equality means disjointness.

If the union is smaller than the sum, the events overlap. The difference is exactly the probability of the intersection. That is why the addition rule can be rearranged to recover the overlap, and why a union that is too large signals an arithmetic error rather than a new phenomenon.

## When disjointness is possible

Two events with probabilities \(P(A)\) and \(P(B)\) can be mutually exclusive only if

\[
P(A) + P(B) \le 1.
\]

If the sum exceeds one, the events must overlap somewhere, because the total probability cannot exceed one. If the sum equals one, the events can be disjoint and together exhaust the sample space. If the sum is below one, disjointness is possible and leaves room for outcomes outside both events.

This inequality is a quick feasibility check. It does not prove that two particular events are disjoint, because it uses only the marginals. It proves whether disjointness is available at all. A positive answer means the model can place the events in separate regions, while a negative answer rules that arrangement out.

## Worked example

One fair die is rolled. Let $A = \{2,4,6\}$ be the event "even" and $B = \{3,6\}$ the event "a multiple of three". The intersection is $\{6\}$, so the events are not mutually exclusive: $P(A \cap B) = 1/6$.

The union is $\{2,3,4,6\}$, with probability $4/6 = 2/3$, and the addition rule confirms it:

$$P(A \cup B) = \frac{3}{6} + \frac{2}{6} - \frac{1}{6} = \frac{4}{6}.$$

Now replace $B$ by $\{1,3,5\}$, the odd outcomes. The intersection is empty, so the events are disjoint and $P(A \cup B) = 3/6 + 3/6 = 1$.

## Derivation of the feasibility bound

For any two events, $A \cup B$ contains $A$, so monotonicity gives $P(A \cup B) \ge P(A)$, and similarly for $B$. The addition rule then yields

$$P(A) + P(B) - P(A \cap B) \ge P(A),$$

so $P(B) \ge P(A \cap B)$, which is already clear. A sharper consequence comes from $P(A \cup B) \le 1$:

$$P(A) + P(B) - P(A \cap B) \le 1.$$

If the events are disjoint, the intersection term is zero, and the inequality becomes $P(A) + P(B) \le 1$. So a sum of marginal probabilities above one proves that disjointness is impossible. A sum at most one only proves that disjointness is available; the actual events may still overlap.
