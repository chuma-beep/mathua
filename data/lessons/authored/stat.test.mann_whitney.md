# The Mann-Whitney U test

The Mann-Whitney U test compares two independent groups using ranks.

## Rank the pooled sample

Combine the two groups and rank all observations. Ties receive average ranks. Keep the group labels so the ranks can be split back.

## Compute U

Sum the ranks in group one and subtract the minimum possible sum. The result is U1. The complementary value U2 is the total number of pairs minus U1.

## Read the test conclusion

Compare the smaller U with a table or a normal approximation. A small U suggests the groups differ in location. The test is distribution-free under the null hypothesis.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Worked example

Two groups of four: $A = 2,5,8,9$ and $B = 1,3,6,7$. Pooling and ranking gives $A$ ranks $2,4,7,8$ with sum $21$, and $B$ ranks $1,3,5,6$ with sum $15$.

$$U_A = R_A - \frac{n_A(n_A+1)}{2} = 21 - 10 = 11, \qquad U_B = 16 - 11 = 5.$$

The smaller statistic is $U = 5$. For samples this small the exact distribution comes from counting the $\binom{8}{4} = 70$ ways to assign four ranks to $A$. Seventeen of those assignments give $U \le 5$, so the two-sided exact p-value is $2(17/70) = 0.486$. The groups are not distinguishable at any usual level.

## Derivation

The statistic $U_A$ counts the pairs in which an observation from $A$ exceeds an observation from $B$:

$$U_A = \#\{(i,j) : A_i > B_j\}.$$

It is related to the rank sum by

$$U_A = R_A - \frac{n_A(n_A+1)}{2},$$

because the smallest possible rank sum for $A$ is $1 + 2 + \cdots + n_A$. Under the null hypothesis the two distributions are identical, so every assignment of the pooled ranks to the two groups is equally likely. Then

$$E[U_A] = \frac{n_A n_B}{2}, \qquad \operatorname{Var}(U_A) = \frac{n_A n_B (N+1)}{12},$$

and for large samples the standardised $U$ is approximately normal. The exact p-value counts the assignments whose $U$ is at least as extreme as the observed one, which is why small samples need a table or enumeration rather than the normal approximation.

The quantity $U_A/(n_A n_B)$ estimates $P(A > B)$, the probability that a random observation from $A$ exceeds one from $B$. That makes the test a comparison of whole distributions, not only of medians, unless the two distributions have the same shape. Ties are handled by average ranks, with a variance correction for the normal approximation.
