# Properties of summation notation

Summation notation is linear. A sum can be split, scaled or combined with another sum over the same index range.

## Linearity

The sum of a constant times a term is the constant times the sum. The sum of a sum is the sum of the sums. These rules let a complicated sum be separated into known pieces.

## Splitting a sum

A sum from one to n can be split at an intermediate index. The two pieces cover the same terms without overlap. Reversing the order is also allowed.

## Changing the index

A shift in the index changes the limits and every occurrence of the index. The total value stays the same. A correct shift preserves the number of terms.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (sigma is linear and shifts cleanly)

For sequences $a_k,b_k$ and constants $\alpha,\beta$,
$$\sum_{k=m}^{n}(\alpha a_k+\beta b_k)=\alpha\sum_{k=m}^{n}a_k+\beta\sum_{k=m}^{n}b_k,\qquad \sum_{k=m}^{n}a_k=\sum_{j=m+c}^{n+c}a_{j-c}.$$

## Proof

Both identities follow by induction on the number of terms. For the base case $n=m$ each side is a single term. The induction step adds one term to both sides and uses the field axioms; the shift is the substitution $j=k+c$, a bijection of the index sets.

## Worked example

**Step 1.** Compute $\sum_{k=1}^{4}(2k+1)$ directly: $3+5+7+9=24$.

**Step 2.** Split by linearity: $2\sum_{k=1}^4 k+\sum_{k=1}^4 1$.

**Step 3.** Substitute the known sums: $2\cdot 10+4$.

**Step 4.** Simplify: $24$.

**Answer.** The sum is $24$, agreeing with the direct count.

**Check.** Shifting the index by $c=2$ gives $\sum_{j=3}^{6}(2(j-2)+1)=1+3+5+7=16$ for the first four odd numbers, which is a different sum; the shift must be applied to the general term too.

### Common mistake

Splitting a product term by term, writing $\sum a_kb_k=\sum a_k\sum b_k$. Linearity holds for sums, not for products.
