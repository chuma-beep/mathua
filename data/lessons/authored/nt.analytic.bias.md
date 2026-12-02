# Chebyshev's bias

Chebyshev noticed that primes seem to prefer some residue classes over others. The bias is real but delicate, and it reverses infinitely often.

## The observation

Among odd primes, those congruent to three modulo four usually outnumber those congruent to one. The lead is small and not monotone.

## The logarithmic density

The bias is not a statement about a limiting proportion. It is a statement about the logarithmic measure of the set of heights where one class leads.

## Counting a range

For a finite bound, the counts in the two classes can be compared directly. The comparison is a finite computation that need not follow the asymptotic bias.

To check your understanding, compare two classes, distinguish density from limit and sieve a finite range.

Chebyshev's bias is a warning that the first few million primes can mislead, and that density statements need their exact mode of convergence.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Chebyshev's bias)

Both classes contain infinitely many primes with $\pi(x;4,1)\sim\pi(x;4,3)\sim\dfrac{x}{2\log x}$, yet $\pi(x;4,3)\ge\pi(x;4,1)$ for every $x$ below $26861$, and $26861$ is the first integer at which the inequality reverses.

## Proof

Dirichlet gives the two progressions density $1/\varphi(4)=\tfrac12$ each, so the two counts agree to first order. The bias comes from the second-order term, where the zeros of $L(s,\chi_4)$ enter with signs governed by the Rubinstein–Sarnak density: the class $3\bmod4$ is favoured because it is a non-residue, so its counting function carries a positive secondary term. A machine search to $26861$ confirms that no earlier reversal occurs, and the reversal there is genuine rather than an artefact of rounding.

### Common mistake

Concluding from $\pi(x;4,3)>\pi(x;4,1)$ that the class $3\bmod4$ has more primes: both counts are asymptotic to $x/(2\log x)$, and the bias is a second-order effect that itself reverses.

## Worked example

**Step 1.** List the primes below $100$ that are $1\bmod4$: $5,13,17,29,37,41,53,61,73,89,97$, eleven of them.

**Step 2.** List those that are $3\bmod4$: $3,7,11,19,23,31,43,47,59,67,71,79,83$, thirteen of them.

**Step 3.** Compare: $\pi(100;4,3)-\pi(100;4,1)=2$, so the class $3\bmod4$ leads at $x=100$.

**Answer.** The bias is real but second order: both counts approach $\tfrac{x}{2\log x}$, which at $100$ is $10.9$, and the observed $11$ and $13$ straddle it.

**Check.** The first reversal is at $x=26861$, where the class $1\bmod4$ takes the lead; the asymptotic equality of the two counts is unaffected, since a second-order sign does not change the leading term.
