# Lebesgue measure

Lebesgue measure extends length to very general subsets of the real line. It is countably additive on disjoint measurable sets and agrees with ordinary length on intervals.

## Measure of an interval

The Lebesgue measure of the interval from a to b is b minus a. Endpoints do not change the measure, so open, closed and half-open intervals of the same endpoints have the same length. A single point has measure zero.

## Disjoint unions

The measure of a finite or countable union of disjoint measurable sets is the sum of their measures. Two separated intervals therefore add their lengths. This is the additivity that makes measure a genuine extension of length. The measure of the support of a function is the measure of the set where the function is nonzero. That is still a set measure, not an integral.

## Overlapping intervals

When intervals overlap, adding their lengths counts the overlap twice. The measure of the union is the length of the larger interval, or the sum of lengths minus the overlap. For intervals from a to b and c to d with a less than c less than b less than d, the union is a to d.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Lebesgue measure on the line)

There is a unique countably additive, translation-invariant measure $m$ on the Borel subsets of $\mathbb{R}$ with $m([a,b]) = b - a$. Its completion is Lebesgue measure, and it is regular in the sense that every measurable set is approximated from inside by closed sets and from outside by open sets.

## Proof

Define $m^*(A)$ as the infimum of total lengths over countable interval covers and restrict to the Carathéodory measurable sets; the previous results give a sigma-algebra with a countably additive measure extending length. Translation invariance holds because translating a cover translates its total length. Uniqueness follows from the monotone class argument: two measures agreeing on intervals agree on the algebra they generate, and hence on the sigma-algebra by the monotone class theorem. Regularity comes from covering by open intervals with total length close to the measure and applying the complement statement.

## Worked example

Compute the measure of the Cantor set by complements.

**Step 1.** Remove the middle third: remaining measure $1 - 1/3 = 2/3$.

**Step 2.** Remove two middle thirds: remaining measure $2/3 - 2/9 = 4/9$.

**Step 3.** After $n$ stages the measure is $(2/3)^n \to 0$.

**Answer.** The Cantor set has measure $0$.

**Check.** The removed intervals total $1/3 + 2/9 + 4/27 + \cdots = 1$, matching the complement, so nothing is left in measure.

### Counterexample

Not every set is measurable, which is why the theorem is stated for Borel sets and then completed. The Vitali construction picks one representative from each coset of $\mathbb{Q}$, and the countably many rational translates of that set are disjoint and fill a bounded interval. Translation invariance and countable additivity would then force a measure $\mu$ with $\sum_{q \in \mathbb{Q} \cap [0,1]} \mu = 3$ while each translate has the same $\mu$, which is impossible. The axiom of choice is essential here.
