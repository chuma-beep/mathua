# Vandermonde's identity

## A sum of products

Choosing \(r\) items from two groups of sizes \(a\) and \(b\) can be done by splitting the choice according to how many come from the first group:

\[\binom{a+b}{r} = \sum_{i=0}^{r} \binom{a}{i}\binom{b}{r-i}.\]

Each term picks \(i\) from the first group and the remaining \(r-i\) from the second, and the terms are disjoint because they differ in \(i\), so they add.

## Evaluating the sum

The identity turns a convolution of two binomial rows into a single coefficient. For \(a = 3\), \(b = 4\) and \(r = 2\) the sum is \(\binom{7}{2} = 21\), which is faster than adding the four products.

When an index falls outside its range the corresponding coefficient is zero, which is what makes the sum run only over the pairs that make sense.

## Where it appears

The identity says the rows of Pascal's triangle convolve to later rows, and it underlies the convolution of two generating functions: the coefficients of a product are sums of products of the two sequences' coefficients.

Recognising a convolution of binomial coefficients is usually faster than expanding it term by term.

## Theorem (Vandermonde convolution)

For non-negative integers $m,n,r$,
$$\binom{m+n}{r}=\sum_{i=0}^{r}\binom{m}{i}\binom{n}{r-i}.$$

## Proof

Count the $r$-element subsets of a set split into parts $A$ with $|A|=m$ and $B$ with $|B|=n$. Such a subset contains $i$ elements of $A$ and $r-i$ of $B$ for exactly one $i$, and for each $i$ there are $\binom{m}{i}\binom{n}{r-i}$ choices. Summing over $i$ counts every subset once.

## Worked example

Verify the identity for $m=2$, $n=3$, $r=2$.

**Step 1.** Left side: $\binom{5}{2}=10$.

**Step 2.** Terms: $\binom{2}{0}\binom{3}{2}=1\cdot 3=3$.

**Step 3.** $\binom{2}{1}\binom{3}{1}=2\cdot 3=6$.

**Step 4.** $\binom{2}{2}\binom{3}{0}=1\cdot 1=1$.

**Step 5.** Sum: $3+6+1=10$.

**Answer.** Both sides equal 10.

**Check.** Listing the pairs from $\{a_1,a_2,b_1,b_2,b_3\}$: two $b$'s (3), one of each (6), two $a$'s (1).

### Common mistake

Summing over all $i$ up to $m+n$ instead of $r$, which adds terms such as $i=3$ where $\binom{2}{3}=0$ and can tempt a hand computation into a negative or undefined binomial coefficient.
