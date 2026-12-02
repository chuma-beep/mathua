# Cartesian products

The Cartesian product of two sets is the set of ordered pairs with the first coordinate from one set and the second from the other. Its size is the product of the sizes.

## Ordered pairs

\(A\times B=\{(a,b):a\in A,\ b\in B\}\). Order matters, so \((a,b)\) and \((b,a)\) are different unless the coordinates coincide.

## Size

For finite sets \(|A\times B|=|A|\cdot|B|\). The counting principle for independent choices is exactly this product rule.

## Relations and functions

A relation from \(A\) to \(B\) is a subset of \(A\times B\). A function is a relation with exactly one pair for each first coordinate.

To check your understanding, pair each element, multiply the sizes and take a subset of pairs.

The product rule of counting is the cardinality of a Cartesian product. Every finite counting argument can be phrased as a product of choices.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (size of a Cartesian product)

For finite sets $A$ and $B$, $|A\times B| = |A|\cdot|B|$.

## Proof

For each $a\in A$ the slice $\{a\}\times B$ has exactly $|B|$ elements, because $b\mapsto (a,b)$ is a bijection onto it. The slices for distinct $a$ are disjoint, since a pair has only one first coordinate. Summing $|B|$ over the $|A|$ choices of $a$ gives $|A|\cdot|B|$. The product is ordered: $(a,b)\neq (b,a)$ unless $a=b$.

## Worked example

Let $A = \{1,2,3\}$ and $B = \{x,y\}$.

**Step 1.** List the slices: $\{1\}\times B = \{(1,x),(1,y)\}$, then $\{(2,x),(2,y)\}$ and $\{(3,x),(3,y)\}$.

**Step 2.** Count: three slices of two pairs each, so $3\cdot 2 = 6$ pairs.

**Answer.** $|A\times B| = 6$, namely all of $(1,x),(1,y),(2,x),(2,y),(3,x),(3,y)$.

**Check.** The reverse product $B\times A$ also has $6$ elements, and indeed $(x,1)$ is in it while $(1,x)$ is not, which shows the two products are different sets of the same size.

### Common mistake

Treating the pairs as unordered and dividing by two. That gives $3$, which is the number of two-element subsets of a four-element set, not the number of ordered pairs.
