# Shattering

A set is shattered when the hypothesis class realises every labelling of it. Shattering is the combinatorial event behind the VC dimension.

## The labelings

A set of \(n\) points has \(2^n\) binary labellings. Shattering requires all of them to be realised.

## Realisation

A labelling is realised when some hypothesis agrees with it on the set. The hypothesis may disagree elsewhere.

## Monotonicity

A subset of a shattered set is shattered. Adding points can only destroy shattering, never create it.

To check your understanding, count the labellings, pick a hypothesis and take a subset.

Shattering is exhaustive labelling by a restricted class.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (shattering means every labelling is realisable)

A set $S$ is shattered by $\mathcal H$ if for every labelling of $S$ there is $h\in\mathcal H$ agreeing with it; intervals on the line shatter two points but not three, and half-spaces in $\mathbb R^d$ shatter $d+1$ points in general position but not $d+2$.

## Proof

For intervals, any two points can be labelled by choosing an interval covering exactly the positive ones. Three ordered points with labels positive-negative-positive would require an interval containing the first and third but not the middle, impossible for a connected interval. For half-spaces, $d+1$ affinely independent points are shattered by the perceptron convergence theorem, while $d+2$ points are affinely dependent and Radon's theorem gives a partition that no hyperplane can separate.

## Worked example

**Step 1.** Points $1,2,3$ on the line, labels $+,-,+$.
**Step 2.** An interval containing 1 and 3 contains 2.
**Step 3.** So the labelling is not realisable and three points are not shattered.

**Answer.** VC dimension of intervals is 2.

**Check.** Two points are shattered: the four labellings correspond to the empty interval, a left interval, a right interval, and one covering both.

### Common mistake

counting points that are correctly classified by one hypothesis; shattering requires a hypothesis for every labelling.
