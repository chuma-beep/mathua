# The Cauchy Product

**Cauchy product:** the series whose terms are the sums of all pairwise products with matching index, the correct way to multiply two series term by term.

## Multiplying series

The product of two series is not formed by multiplying them term by term; it is formed by collecting all pairs of terms whose indices sum to the same value. The coefficient of the n-th power in the product is the sum of the products of the coefficients whose indices add to n. This is exactly what happens when two polynomials are multiplied and then the finite sums are replaced by series, so the Cauchy product is the natural extension of polynomial multiplication to infinite series.

## Convergence of the product

When both series converge absolutely, the Cauchy product converges absolutely and its sum is the product of the two sums. The proof groups the double sum by the index sum, which absolute convergence lets you do without changing the value. If only one series is absolutely convergent and the other merely convergent, the product still converges to the product of the sums, by the Mertens theorem. If neither is absolutely convergent, the product may fail to converge at all, so the hypothesis is not cosmetic.

## The geometric example

Multiplying the geometric series by itself is the cleanest example: the coefficient of the n-th power is the number of index pairs that add to n, which is n plus one. The product is therefore the series of n plus one times the n-th power, whose radius matches the geometrically determined radius of the factors. Reading the coefficient as a count of pairs is the intuition behind every Cauchy product and shows why the coefficient grows rather than staying constant.

## Derivation

Let $A_N=\sum_{n=0}^Na_n$ and $B_N=\sum_{n=0}^Nb_n$, and define the Cauchy product

$$c_n=\sum_{k=0}^n a_kb_{n-k}.$$

The partial sum $C_N=\sum_{n=0}^Nc_n$ collects every product $a_kb_j$ with $k+j\le N$, once. If both series converge absolutely, the double sum is absolutely summable, so it can be rearranged freely:

$$\sum_{n=0}^\infty c_n=\sum_{k,j\ge0}a_kb_j=\left(\sum_{k=0}^\infty a_k\right)\left(\sum_{j=0}^\infty b_j\right).$$

The product therefore converges to the product of the sums. Absolute convergence is what licenses the rearrangement; with conditional convergence the product may fail to converge, or may converge to a different value. Mertens' theorem weakens the hypothesis: if one series converges absolutely and the other converges, the Cauchy product still converges to the product of the sums. The binomial theorem for $\sum\binom nk a^kb^{n-k}$ is the model case, with both factors equal to the geometric series.
