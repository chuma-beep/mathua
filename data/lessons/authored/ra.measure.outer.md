# Outer measure

Outer measure assigns a size to every subset of the line by covering it with intervals. It is the first step of the Lebesgue construction.

## Covering by intervals

The outer measure of \(A\) is the infimum of the total lengths of countable covers by open intervals. A single point has outer measure 0, since an interval of length 0.001 covers it. The rationals in \([0,1]\) also have outer measure 0, because they are countable and each point can be given an interval of length \(\varepsilon/2^k\).

## Monotonicity and subadditivity

If \(A \subseteq B\) then \(m^*(A) \le m^*(B)\). Also \(m^*(A \cup B) \le m^*(A) + m^*(B)\). For \(A = [0,1]\) and \(B = [1,2]\) the two measures are both 1 and the sum is 2, which is the measure of the union. The inequality can be strict for sets that overlap in a complicated way.

## From outer to Lebesgue

Outer measure is not additive on all sets. A Vitali set built from one representative of each coset of the rationals has positive outer measure, and its complement has outer measure 1. The two numbers add to more than 1, which is the measure of the interval. Restricting to the sets that split every test set additively removes the pathology and produces Lebesgue measure.

Outer measure covers first and asks questions later, and the questions are answered by the splitting criterion.

## Theorem (Outer measure is monotone and countably subadditive)

For the Lebesgue outer measure $m^*$, if $A \subseteq B$ then $m^*(A) \le m^*(B)$, and $m^*\left(\bigcup_n A_n\right) \le \sum_n m^*(A_n)$.

## Proof

Monotonicity: every cover of $B$ by intervals also covers $A$, so the infimum over covers of $A$ is at most that over covers of $B$. Subadditivity: given $\varepsilon > 0$ choose for each $n$ a cover of $A_n$ by intervals with total length below $m^*(A_n) + \varepsilon/2^{n+1}$; the union of all these intervals covers $\bigcup_n A_n$ and has total length below $\sum_n m^*(A_n) + \varepsilon$. Taking the infimum over $\varepsilon$ gives the claim.

## Worked example

Bound the outer measure of $\mathbb{Q} \cap [0,1]$.

**Step 1.** Enumerate the rationals in $[0,1]$ as $q_1, q_2, \ldots$

**Step 2.** Cover $q_n$ by an interval of length $\varepsilon/2^n$.

**Step 3.** The total length is $\varepsilon$, and the union covers all of $\mathbb{Q} \cap [0,1]$.

**Answer.** $m^*(\mathbb{Q} \cap [0,1]) = 0$.

**Check.** The bound holds for every $\varepsilon > 0$, and outer measure is nonnegative, so the value is exactly $0$.

### Counterexample

Outer measure is not additive, which is why the Carathéodory condition is needed. Splitting $[0,1]$ into the rationals and the irrationals, both pieces have outer measure $1$: the irrationals contain an interval-like bulk, and the rationals can be shifted by a rational to sit inside any interval. Yet $m^*([0,1]) = 1$, so $1 \ne 1 + 1$. Subadditivity holds while additivity fails.
