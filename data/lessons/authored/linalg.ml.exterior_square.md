# Exterior squares

The exterior square is the quotient of the tensor square by the relation that identifies a tensor with the negative of its swap. It records oriented area.

## Dimension

A basis is indexed by unordered pairs of distinct basis vectors. For dimension n that gives n(n-1)/2 basis elements.

## Alternation

The exterior product of a vector with itself is zero, because swapping the two factors multiplies the tensor by minus one. This is the defining sign rule.

## Area

In two dimensions the exterior square is one-dimensional. Its coordinate is the signed area of the parallelogram spanned by the two vectors.

To check your understanding, count distinct pairs, apply the sign rule and read the two-dimensional case.

Exterior algebra is the algebra of oriented volume, and its dimension counts subsets of a basis.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (dimension of the exterior square)

The exterior square $\Lambda^2V$ of an $n$-dimensional space has dimension $\binom n2$, realised by $v\wedge w=-w\wedge v$ and $v\wedge v=0$.

## Proof

By the previous result on alternating forms, the dual statement holds: alternating bilinear forms on $V$ have dimension $\binom n2$. Since $\Lambda^2V$ is naturally the dual of the space of alternating 2-forms, it has the same dimension, and the basis $e_i\wedge e_j$ with $i<j$ has $\binom n2$ elements. The relations follow from alternation applied to those basis pairs.

## Worked example

Let $V=\mathbb R^3$ with basis $e_1,e_2,e_3$.

**Step 1.** The basis of $\Lambda^2V$ is $e_1\wedge e_2$, $e_1\wedge e_3$, $e_2\wedge e_3$.

**Step 2.** $\binom32=3$, matching.

**Step 3.** Compute $(e_1+e_2)\wedge(e_2+e_3)=e_1\wedge e_2+e_1\wedge e_3+e_2\wedge e_3$ (the $e_2\wedge e_2$ term vanishes).

**Answer.** Dimension 3 with the coordinates $(1,1,1)$ in that basis.

**Check.** Swapping the two factors negates every term, since each is a wedge of distinct basis vectors.

### Common mistake

Including the pairs $i=j$, which are zero, or counting both orders and so doubling the dimension.
