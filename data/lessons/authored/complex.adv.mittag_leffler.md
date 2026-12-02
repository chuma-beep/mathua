# The Mittag-Leffler theorem

The Mittag-Leffler theorem builds a meromorphic function from its prescribed principal parts at its poles.

## List the poles

The poles are isolated and have prescribed orders. Each pole has a principal part, a finite sum of negative powers. The theorem constructs a function with exactly those poles.

## Find the principal parts

The principal part is the negative-power part of the Laurent series at the pole. For cosecant at k pi the pole is simple. Its residue is minus one raised to k.

## Build the series

The Mittag-Leffler expansion sums the principal parts plus convergence terms. The convergence terms are polynomials chosen to make the sum converge. The result is meromorphic with the prescribed poles.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Mittag-Leffler)

Let $\{z_n\}$ be a discrete set in a domain $D$ and let $P_n$ be prescribed principal parts at $z_n$ (finite Laurent tails in $1/(z-z_n)$). Then there is a meromorphic function on $D$ whose principal part at each $z_n$ is exactly $P_n$, and with no other poles.

## Proof

Enumerate the poles and choose for each $n$ a small closed disc $K_n$ around $z_n$ containing no other pole. On a compact exhaustion $D = \bigcup D_m$ the set of poles with $z_n \notin D_m$ is finite for each $m$.

Let $P_n$ be given. Subtract from $P_n$ a Taylor polynomial $T_n$ chosen so that $|P_n - T_n| < 2^{-n}$ on $D_m$ for $z_n \notin D_m$; this is possible because $P_n$ is analytic at points away from $z_n$ and its Taylor series converges there uniformly. Then
$$f(z) = \sum_{n} \big(P_n(z) - T_n(z)\big)$$
converges normally on $D$, because beyond finitely many $n$ each summand is smaller than $2^{-n}$ on $D_m$. Normal convergence gives a meromorphic $f$ whose only poles are the $z_n$, with principal part $P_n$ at each, since every $T_n$ is analytic at $z_n$.

## Worked example

**Step 1.** Prescribe double poles at every integer with principal part $1/(z-n)^2$:
$$f(z) = \sum_{n\in\mathbb{Z}} \frac{1}{(z-n)^2}.$$
This converges normally away from $\mathbb{Z}$, so it is meromorphic with exactly those double poles.

**Step 2.** Evaluate at $z = 1/2$, where every term is finite:
$$f\left(\tfrac12\right) = \sum_{n\in\mathbb{Z}} \frac{1}{(\tfrac12 - n)^2} = \sum_{n\in\mathbb{Z}} \frac{4}{(1-2n)^2} = 8\sum_{k \text{ odd},\, k>0}\frac{1}{k^2}.$$

**Step 3.** Use $\sum_{k \text{ odd}} 1/k^2 = \pi^2/8$:
$$f\left(\tfrac12\right) = 8\cdot\frac{\pi^2}{8} = \pi^2 .$$

**Step 4.** Compare with the closed form $\pi^2/\sin^2(\pi z)$ at $z = 1/2$, which is $\pi^2/1 = \pi^2$.

**Answer.** The series equals $\pi^2/\sin^2(\pi z)$, and the prescribed principal parts are exactly the double poles of that function at the integers.

**Check.** The identity is consistent at $z = 1/4$: the series gives $16\sum_{k \text{ odd}} 1/k^2 = 2\pi^2$ and the closed form gives $\pi^2/\sin^2(\pi/4) = 2\pi^2$.

### Common mistake

Writing the principal part at a double pole as $a/(z-z_n)$ instead of $a/(z-z_n)^2 + b/(z-z_n)$. The order of the pole is part of the prescription, and dropping the leading order changes the function.
