# Gaussian binomial coefficients

Gaussian binomial coefficients belongs to discrete_math.combinatorics. This lesson separates the idea into three question families: evaluate at q, lattice-path interpretation and recurrence. Each section names the object, shows the computation and states how to check the result.

## Evaluate at q

The first family asks for evaluate at q. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Lattice-path interpretation

The second family asks for lattice-path interpretation. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Recurrence

The third family asks for recurrence. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood gaussian binomial coefficients, not just memorised a formula.

## Theorem (the Gaussian binomial counts subspaces)

For $q>1$ the Gaussian binomial
$$\binom{n}{k}_q=\prod_{i=1}^{k}\frac{q^{n-k+i}-1}{q^{i}-1}$$
is a polynomial in $q$ with non-negative integer coefficients, and for prime powers $q$ it equals the number of $k$-dimensional subspaces of $\mathbb F_q^n$.

## Proof

Count ordered $k$-tuples of linearly independent vectors: the first has $q^n-1$ choices, the second $q^n-q$, and the $j$-th $q^n-q^{j-1}$, giving $\prod_{j=1}^{k}(q^n-q^{j-1})$ tuples. Each $k$-dimensional subspace is counted once for each of its ordered bases, of which there are $\prod_{j=1}^{k}(q^k-q^{j-1})$. Dividing gives
$$\prod_{j=1}^{k}\frac{q^n-q^{j-1}}{q^k-q^{j-1}}=\prod_{i=1}^{k}\frac{q^{n-k+i}-1}{q^i-1},$$
after reindexing $i=k-j+1$. The value is a count, hence an integer, and the $q$-Pascal rule $\binom nk_q=\binom{n-1}{k-1}_q+q^k\binom{n-1}{k}_q$ follows by splitting subspaces according to whether they lie in a fixed hyperplane.

## Worked example

Count the $2$-dimensional subspaces of $\mathbb F_2^4$, that is $\binom42_2$.

**Step 1.** $\binom42_2=\dfrac{(2^{4-2+1}-1)(2^{4-2+2}-1)}{(2^1-1)(2^2-1)}=\dfrac{(2^3-1)(2^4-1)}{(2-1)(4-1)}$.

**Step 2.** That is $\dfrac{7\cdot15}{1\cdot3}=\dfrac{105}{3}=35$.

**Step 3.** Cross-check by counting bases: $\dfrac{(16-1)(16-2)}{(4-1)(4-2)}=\dfrac{15\cdot14}{3\cdot2}=35$.

**Answer.** $\binom42_2=35$ two-dimensional subspaces.

**Check.** Each of the $35$ planes contains $2^2-1=3$ nonzero vectors, and the $15$ nonzero vectors of $\mathbb F_2^4$ are covered exactly $35\cdot3/15=7$ times, so every nonzero vector lies in seven planes, which matches the duality $\binom42_2=\binom42_2$ and the number of planes through a line, $7$.

### Common mistake

Substituting $q=1$ into the formula gives $0/0$; the correct limit is the ordinary binomial $\binom nk$, obtained by taking limits term by term. Evaluating the product with the factor order reversed is harmless, but dropping the $q^{n-k+i}$ shift is not: it produces the wrong polynomial.
