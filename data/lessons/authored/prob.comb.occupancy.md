# Occupancy problems

Occupancy problems place balls into boxes and ask about empty boxes, collisions or the largest load.

## Empty boxes

With \(m\) balls and \(n\) boxes, the expected number of empty boxes is \(n(1-1/n)^m\).

## Poisson limit

When both counts grow together, the occupancy counts become independent Poisson variables.

## Maximum load

With as many balls as boxes, the largest load grows like \(\log n/\log\log n\).

To check your understanding, fix a box, let both counts grow and compare n balls with n boxes.

Occupancy counts balance emptiness against collisions.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Empty boxes and the Poisson limit)

Throw \(m\) balls independently and uniformly into \(n\) boxes. The expected
number of empty boxes is
\[
n\left(1-\frac1n\right)^m.
\]
If \(m,n\to\infty\) with \(m/n\to\lambda\), the numbers of boxes holding
\(0,1,2,\dots\) balls converge jointly to independent Poisson\((\lambda)\) variables.

## Proof

For box \(j\) let \(I_j\) be the indicator that it stays empty. Then
\(\Pr(I_j=1)=(1-1/n)^m\), and linearity gives the expectation. For the limit,
the vector of occupancy counts is multinomial with cell probabilities
\[
p_k=\binom{m}{k}\left(\frac1n\right)^k\left(1-\frac1n\right)^{m-k}.
\]
Its falling factorial moments have the form
\[
\mathbb{E}\left[(N_{k_1})_{r_1}\cdots(N_{k_s})_{r_s}\right]
= (n)_{r}\prod_i p_{k_i}^{r_i},
\qquad r=\sum_i r_i,
\]
and as \(n\to\infty\) with \(m/n\to\lambda\) this tends to
\(\prod_i\lambda^{r_i}\), the falling factorial moments of independent
Poisson\((\lambda)\) variables. Falling factorial moments determine the joint law,
so the limit is independent Poisson.

## Worked example

Take \(m=100\) balls and \(n=100\) boxes. The expected number of empty boxes is
\[
100\left(1-\frac{1}{100}\right)^{100} = 100\cdot 0.99^{100}.
\]
Now \(\ln 0.99=-0.0100503\), so \(100\ln 0.99=-1.00503\) and
\(0.99^{100}=e^{-1.00503}=0.36603\). Multiplying by 100 gives \(36.603\).

**Answer.** About \(36.6\) empty boxes out of 100. The Poisson\((1)\) approximation gives
\(100e^{-1}=36.79\), which is close.

**Check.** \(0.99^{100}=0.36603\) and \(100\cdot 0.36603=36.603\). Equivalently
\(e^{-1.00503}=0.36603\).

### Common mistake

With as many balls as boxes, the empty fraction is about \(e^{-1}=0.368\), not
one half. The load of a fixed box is approximately Poisson with mean 1, and
\(\Pr(\text{empty})=e^{-1}\). Half the boxes would be empty only if the mean load
were \(\ln 2\approx 0.693\).
