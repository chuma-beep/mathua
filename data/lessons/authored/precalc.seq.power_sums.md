# Sums of powers

The sums of the first n integers, squares and cubes have closed formulas. They turn many finite sums into arithmetic.

## Sum of the first n integers

The sum from one to n of k is n times n plus one divided by two. Pairing the first and last terms explains the formula. The result is always an integer.

## Squares and cubes

The sum of squares is n times n plus one times 2n plus one divided by six. The sum of cubes is the square of the sum of the first n integers. Both formulas are exact for every positive n.

## Using the formulas

Split a combined sum into power sums and constants. Apply the formulas term by term. Check the result on a small n before trusting a long calculation.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (power sums)

For every $n\ge1$,
$$ \sum_{k=1}^{n}k=\frac{n(n+1)}{2},\qquad \sum_{k=1}^{n}k^2=\frac{n(n+1)(2n+1)}{6},\qquad \sum_{k=1}^{n}k^3=\left(\frac{n(n+1)}{2}\right)^2. $$

## Proof

The telescoping identity $(k+1)^2-k^2=2k+1$ summed from $1$ to $n$ gives $2\sum k+n=(n+1)^2-1$, hence $\sum k=n(n+1)/2$. Likewise $(k+1)^3-k^3=3k^2+3k+1$ summed gives $3\sum k^2+3\sum k+n=(n+1)^3-1$; substituting $\sum k$ and simplifying gives $\sum k^2=n(n+1)(2n+1)/6$. For cubes, $(k+1)^4-k^4=4k^3+6k^2+4k+1$ summed and simplified gives $\sum k^3=\left[n(n+1)/2\right]^2$.

## Worked example

Evaluate $\sum_{k=1}^{4}k$, $\sum_{k=1}^{4}k^2$ and $\sum_{k=1}^{4}k^3$ both ways.

**Step 1.** Directly: $1+2+3+4=10$; $1+4+9+16=30$; $1+8+27+64=100$.

**Step 2.** By formula with $n=4$: $\dfrac{4\cdot5}{2}=10$; $\dfrac{4\cdot5\cdot9}{6}=\dfrac{180}{6}=30$; $10^2=100$.

**Step 3.** Note the cube identity predicts $\sum k^3=\left(\sum k\right)^2$, which the numbers confirm.

**Answer.** The three sums are $10$, $30$ and $100$.

**Check.** At $n=1$ every formula gives $1$; at $n=2$ they give $3$, $5$ and $9=3^2$.

### Common mistake

Using $\sum k^3=\left(\sum k^2\right)^2$ or forgetting the $2n+1$ factor in the square sum. The cube sum squares the *first* power sum, not the second.
