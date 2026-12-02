# VC dimension

The VC dimension is the largest set a hypothesis class can shatter. It measures capacity without reference to a data distribution.

## Intervals on a line

Intervals shatter two points but not three. Their VC dimension is two.

## Half-spaces

Affine half-spaces in \(d\) dimensions have VC dimension \(d+1\). The extra dimension comes from the bias term.

## Rectangles

Axis-aligned rectangles in the plane shatter four points but not five. Their VC dimension is four.

To check your understanding, shatter two points, count the parameters and shatter four points.

VC dimension counts the points a class can label in every possible way.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the VC dimension controls growth)

The VC dimension of $\mathcal H$ is the largest $d$ such that some $d$ points are shattered; for a class of VC dimension $d$ the growth function satisfies $\Pi_{\mathcal H}(n)\le\sum_{i=0}^{d}\binom ni$, so for $n>d$ it is $O(n^d)$ rather than $2^n$.

## Proof

Sauer's lemma is proved by induction on $n$ and $d$: splitting the set of dichotomies by the label of a new point gives two families, one of which has VC dimension at most $d-1$ on the remaining points, and the binomial recurrence follows. The polynomial growth is what allows uniform convergence for infinite classes, since $\log\Pi_{\mathcal H}(n)=O(d\log n)$ replaces $\log|\mathcal H|$.

## Worked example

**Step 1.** $n=10$, $d=2$.
**Step 2.** The sum is $1+10+45=56$.
**Step 3.** The unrestricted count would be $2^{10}=1024$.

**Answer.** at most 56 of the 1024 labelings are realisable.

**Check.** For $n\le d$ the sum equals $2^n$, so the bound is tight in the shattering regime and becomes restrictive only beyond $d$.

### Common mistake

confusing VC dimension with the number of parameters; the class of sine functions has one parameter and infinite VC dimension.
