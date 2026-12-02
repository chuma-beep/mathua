# The multinomial theorem

The multinomial theorem expands a power of a sum with more than two terms. Each monomial coefficient counts the ways to choose the exponents.

## The multinomial coefficient

The coefficient of a product of powers is the factorial of the total exponent divided by the product of the factorials of the exponents. The exponents must sum to the total. The coefficient is an integer.

## Number of terms

The number of monomials in the expansion of a sum of m terms raised to n is the combinations of n plus m minus one choose m minus one. For three terms this is n plus two choose two. The count includes monomials with zero exponents.

## Evaluating at one

Setting every variable to one turns the expansion into the sum of all coefficients. The sum equals m to the n. This is a quick check on a computed expansion.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (multinomial count)

The number of distinct arrangements of $n$ objects of $r$ types, with $k_1,\dots,k_r$ of each type and $\sum k_i=n$, is
$$ \binom{n}{k_1,\dots,k_r}=\frac{n!}{k_1!\,k_2!\cdots k_r!}. $$

## Proof

Choose the positions of type 1 in $\binom{n}{k_1}$ ways, then type 2 among the remaining $n-k_1$ in $\binom{n-k_1}{k_2}$ ways, and so on. The product telescopes:
$$ \binom{n}{k_1}\binom{n-k_1}{k_2}\cdots=\frac{n!}{k_1!\,k_2!\cdots k_r!}. $$
Every arrangement is produced exactly once, so the count is exact.

## Worked example

Count the distinct arrangements of the letters of MISSISSIPPI.

**Step 1.** Letters: M once, I four times, S four times, P twice; total $n=11$.

**Step 2.** Count $=\dfrac{11!}{1!\,4!\,4!\,2!}$.

**Step 3.** $11!=39{,}916{,}800$ and $4!\cdot4!\cdot2!=24\cdot24\cdot2=1152$.

**Step 4.** $39{,}916{,}800/1152=34{,}650$.

**Answer.** $34{,}650$ distinct arrangements.

**Check.** If all 11 letters were distinct the count would be $11!=39{,}916{,}800$; the repeated letters reduce it by the factor $1152$, and $39{,}916{,}800/34{,}650=1152$.

### Common mistake

Dividing by $4!4!2!$ but forgetting that each group's permutations are independent, or using $4!$ once for both I and S. Each repeated letter contributes its own factorial.
