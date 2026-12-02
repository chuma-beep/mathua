# Quasi-Monte Carlo

Quasi-Monte Carlo replaces random points with a low-discrepancy sequence. The points fill the domain more evenly, so the error falls faster than the random rate in low dimension.

## Discrepancy

Discrepancy measures the largest gap between the empirical and true fraction of points in a box. A low-discrepancy sequence keeps it small.

## Error rate

For a smooth integrand the error is about \(O((\log N)^{d}/N)\), better than \(N^{-1/2}\) when d is modest. The logarithm eventually dominates in high dimension.

## Randomisation

Scrambling restores unbiasedness and gives a computable error estimate. The scrambled sequence keeps its low discrepancy.

To check your understanding, compare counts in a box, compare with the random rate and scramble the sequence.

Evenly spread points beat random ones until the dimension catches up.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (low-discrepancy sequences beat random sampling in low dimension)

A quasi-Monte Carlo rule using $N$ points of discrepancy $D_N$ has integration error bounded by $V(f)D_N$; for the van der Corput and Sobol sequences $D_N=O((\log N)^d/N)$, so the error is nearly $N^{-1}$ instead of $N^{-1/2}$.

## Proof

The Koksma-Hlawka inequality bounds the quadrature error by the variation of $f$ times the star discrepancy of the point set. Low-discrepancy sequences are constructed so that every axis-aligned box contains close to its fair share of points, which is the discrepancy bound quoted; the logarithm comes from the $d$ nested one-dimensional projections each contributing a factor $\log N$.

## Worked example

**Step 1.** The van der Corput sequence in base 2 begins $0.5,\,0.25,\,0.75,\,0.125,\,0.625,\,0.375,\,0.875$.
**Step 2.** For $N=8$ the points are evenly spread with a gap of at most $1/8$, so the discrepancy is $1/8$.
**Step 3.** Eight independent uniform points typically leave a gap of about $\log 8/8=0.26$.

**Answer.** discrepancy $0.125$ deterministic against a typical random gap of $0.26$.

**Check.** The sequence fills the interval systematically, so every prefix has discrepancy at most $1/N$ in one dimension, which is the optimal rate.

### Common mistake

using a quasi-random sequence in 100 dimensions and expecting the same gain; the $(\log N)^d$ factor overwhelms the $1/N$ rate when $d$ is large.
