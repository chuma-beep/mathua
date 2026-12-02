# The Cantor function

The Cantor function is a continuous nondecreasing map of \([0,1]\) onto itself that is constant on each interval removed from the Cantor set. It is the standard example of a continuous function that is not absolutely continuous.

## The staircase construction

At the first stage remove the middle third and set the function to \(1/2\) there. At the next stage set it to \(1/4\) and \(3/4\) on the two new middle thirds. This gives \(C(1/3) = C(2/3) = 1/2\), and \(C(1/9) = 1/4\). Continuing on the remaining intervals defines \(C\) everywhere as a limit.

## Flat intervals

The function is constant on every removed interval. Those intervals have total length 1, so the derivative is zero on a set of full measure. On the Cantor set, which has measure zero, the function still climbs from 0 to 1.

## A singular function

A singular function is continuous and nondecreasing. Its derivative is zero almost everywhere. The Cantor function is the model case, and it satisfies \(C(1) - C(0) = 1\) while \(\int_0^1 C'(t)\,dt = 0\). It also maps the Cantor set onto \([0,1]\), so it is not injective.

The Cantor function separates continuity from absolute continuity, and its flat steps show that a derivative can vanish almost everywhere while the function still climbs.

## Theorem (The Cantor–Lebesgue function)

There is a continuous nondecreasing $F : [0,1] \to [0,1]$ with $F(0) = 0$, $F(1) = 1$, constant on each interval removed in the Cantor construction, and differentiable with $F' = 0$ almost everywhere.

## Proof

On the middle third $(1/3, 2/3)$ set $F = 1/2$; on the removed thirds of the remaining intervals set $F = 1/4$ and $3/4$; continue on the $2^n$ intervals removed at stage $n$, assigning the constant value $(2k+1)/2^{n+1}$. The construction is consistent because the values assigned on adjacent intervals agree at shared endpoints, and it is uniformly continuous since the oscillation on any stage-$n$ gap is $2^{-n}$. Extend to $[0,1]$ by continuity. The derivative vanishes on the complement of the Cantor set, which has full measure.

## Worked example

Evaluate the Cantor function at $1/4$ and $1/3$.

**Step 1.** $1/4 = 0.020202\ldots_3$ lies in the Cantor set, and the ternary digits $0,2$ encode the binary digits of $F$: $0.010101\ldots_2 = 1/3$.

**Step 2.** $1/3 = 0.0222\ldots_3$ gives $0.0111\ldots_2 = 1/2$.

**Step 3.** Both values match the plateau assignments.

**Answer.** $F(1/4) = 1/3$ and $F(1/3) = 1/2$.

**Check.** The function is nondecreasing, and $1/4 < 1/3$ with $1/3 < 1/2$, consistent with the ordering.

### Counterexample

The Cantor function refutes the naive form of the fundamental theorem of calculus. It is continuous and differentiable almost everywhere with $F' = 0$ there, so $\int_0^1 F' = 0$, yet $F(1) - F(0) = 1$. The function is not absolutely continuous, and its growth is concentrated on a set of measure zero.
