# The integral of a simple function

A simple function takes finitely many values on measurable sets. Its integral is the sum of each value times the measure of the set where it is attained.

## Simple functions

A simple function is a finite linear combination of indicator functions of measurable sets. It is the first class of functions for which the Lebesgue integral is defined directly. The sets are usually taken disjoint when the representation is used for integration. The measure of the support is the measure of the set where the function is nonzero. It is not the same as the integral: the integral weights each level set by its measure, so a function equal to 2 on a set of measure 3 has integral 6 while its support has measure 3.

## Integrating over disjoint intervals

If a simple function equals c1 on one interval and c2 on a disjoint interval, its integral is c1 times the length of the first plus c2 times the length of the second. This is the finite version of the general formula. The intervals do not need to have equal length.

## Counting measure

On a finite set with counting measure, the integral of a function is the sum of its values with the prescribed weights. The weights play the role of lengths. A simple function on finitely many atoms therefore reduces to a finite sum.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Linearity and monotonicity of the simple integral)

Let $s = \sum_{i=1}^{m} a_i \mathbf{1}_{A_i}$ and $t = \sum_{j=1}^{n} b_j \mathbf{1}_{B_j}$ be nonnegative simple functions in canonical form. Then $\int (s + t) = \int s + \int t$, $\int cs = c\int s$ for $c \ge 0$, and $s \le t$ pointwise implies $\int s \le \int t$.

## Proof

Refine both representations to the common partition by the sets $A_i \cap B_j$, on which $s + t$ has the constant value $a_i + b_j$. Then $\int(s+t) = \sum_{i,j}(a_i + b_j)m(A_i \cap B_j) = \sum_i a_i m(A_i) + \sum_j b_j m(B_j)$ using countable additivity over each partition. Monotonicity follows because $t - s \ge 0$ is a nonnegative simple function whose integral is at least zero.

## Worked example

Compute $\int_0^2 s$ for $s = 1$ on $[0,1)$ and $s = 3$ on $[1,2]$.

**Step 1.** The canonical form is $s = 1\cdot\mathbf{1}_{[0,1)} + 3\cdot\mathbf{1}_{[1,2]}$.

**Step 2.** The measures of the pieces are $1$ each.

**Step 3.** The integral is $1\cdot1 + 3\cdot1 = 4$.

**Answer.** $\int_0^2 s = 4$.

**Check.** The average value is $2$, and the trapezoid with heights $1$ and $3$ over length $2$ also gives $4$, as intuition suggests.

### Counterexample

Additivity needs disjointness or the canonical form, and careless writing breaks it. If one writes $s = \mathbf{1}_{[0,2]} + \mathbf{1}_{[0,1]}$ and multiplies measures blindly, the result is $2 + 1 = 3$, but the true values are $2$ on $[0,1]$ and $1$ on $(1,2]$, whose integral is $2\cdot1 + 1\cdot1 = 3$. Here the answer agrees by luck; change the second interval to $[0,1.5]$ and the naive sum $2 + 1.5$ disagrees with the true $2\cdot1 + 1\cdot1 + 0\cdot0.5 = 3$. The canonical form is what makes the formula a theorem.
