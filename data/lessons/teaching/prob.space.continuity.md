# Continuity of Probability

**Continuity from below:** If the events $A_1 \subseteq A_2 \subseteq \cdots$ increase to a union $A$, then $P(A_n)$ tends to $P(A)$.

## Increasing sequences

The union of an increasing sequence can be written as a disjoint union of the increments: the first event, then each new event with the previous one removed. Countable additivity applies to those disjoint increments, and the resulting series has partial sums exactly $P(A_n)$. Letting $n$ grow gives the limit, which is why continuity is not an extra axiom but a theorem about the original ones.

## Worked: a geometric union

Let the events be nested with $P(A_n) = 1 - 2^{-n}$. The sequence increases to probability one, so the union has probability one even though no single $A_n$ ever attains it. Continuity makes the limiting statement meaningful: the probability of the whole union is the limit of the finite probabilities, not a value assumed at some finite stage.

## Continuity from above

For a decreasing sequence $A_1 \supseteq A_2 \supseteq \cdots$ with intersection $A$, the same argument on complements gives $P(A_n) \to P(A)$, provided the first event has finite probability. The finiteness condition is not decorative: with an infinite starting measure, subtracting limits can produce an indeterminate form. Both directions together are called the continuity of probability.

## Theorem (continuity of probability from below and above)

If $A_1\subseteq A_2\subseteq\cdots$ then $P(\bigcup_nA_n)=\lim_nP(A_n)$, and if $B_1\supseteq B_2\supseteq\cdots$ then $P(\bigcap_nB_n)=\lim_nP(B_n)$.

## Proof

For the increasing case set $C_1=A_1$ and $C_n=A_n\setminus A_{n-1}$; the $C_n$ are disjoint with union $\bigcup_nA_n$ and $A_n=C_1\cup\cdots\cup C_n$. Additivity gives $P(\bigcup_nA_n)=\sum_nP(C_n)=\lim_n\sum_{k\le n}P(C_k)=\lim_nP(A_n)$. The decreasing case follows by applying the first to $A_n=B_1\setminus B_n$ and using $P(B_1\setminus B_n)=P(B_1)-P(B_n)$.

## Worked example

A coin is tossed repeatedly and $A_n$ is the event that the first head appears by toss $n$, with $P(A_n)=1-2^{-n}$.

**Step 1.** The $A_n$ increase, and $\bigcup_nA_n$ is the event that some head eventually appears.

**Step 2.** $\lim_nP(A_n)=\lim_n(1-2^{-n})=1$.

**Step 3.** So a head appears almost surely, and the probability of an infinite run of tails is 0.

**Answer.** $P(\text{eventual head})=1$ and $P(\text{all tails})=0$.

**Check.** The complementary decreasing events $A_n^c$ have $P(A_n^c)=2^{-n}\to0$, and $\bigcap_nA_n^c$ is the all-tails event, so both routes agree.

### Common mistake

assuming $P(\bigcup_nA_n)=\lim_nP(A_n)$ without monotonicity. For events that are not nested the limit need not exist, and countable additivity cannot be replaced by a limit of partial probabilities.
