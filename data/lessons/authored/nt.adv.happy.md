# Happy numbers

A happy number reaches 1 under the map that sums the squares of the digits. Unhappy numbers eventually enter a cycle.

## The digit-square map

Replace a number by the sum of the squares of its decimal digits. Repeat the operation. The map is deterministic, so the sequence is fixed once the starting number is chosen.

## The happiness test

A number is happy when its digit-square sequence reaches 1. It is unhappy when the sequence enters the cycle that contains 4. Every starting value does one or the other.

## Searching forward

To find the next happy number after a bound, test successive integers with the digit-square map. The first one that reaches 1 is the answer. The search is finite and usually short.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (the digit-square map ends in a cycle)

Let $S(n)$ be the sum of the squares of the decimal digits of $n$. Iterating $S$ from any positive integer eventually reaches $1$ or the cycle $4\to16\to37\to58\to89\to145\to42\to20\to4$.

## Proof

For $n$ with $d$ digits, $S(n)\le 81d$, while $n\ge 10^{d-1}$. Once $d\ge 3$ we have $81d<10^{d-1}\le n$, so the iteration strictly decreases until it reaches a number below $1000$, and then below $243$. Checking every value up to $243$ by direct iteration (each step computable by hand or in a short loop) gives only the fixed point $1$ and the nine-term cycle above. Since the map is deterministic, every starting value falls into one of these two eventual behaviours.

## Worked example

Decide whether $19$ is happy.

**Step 1.** $S(19)=1+81=82$.

**Step 2.** $S(82)=64+4=68$.

**Step 3.** $S(68)=36+64=100$.

**Step 4.** $S(100)=1$.

**Answer.** The orbit is $19\to82\to68\to100\to1$, so $19$ is happy.

**Check.** The sum of digit squares is unbounded above but bounded below by $1$, so reaching $1$ is absorbing: $S(1)=1$.

### Common mistake

Applying the map to the sum of digits rather than the sum of squared digits. With squares, $13\to10\to1$; with plain digits, $13\to4$ and the same start would be misclassified; also $4$ is the small attractor, so a run that reaches $4$ is unhappy, not happy.
