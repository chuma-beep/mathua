# Rademacher complexity

Rademacher complexity measures how well a class correlates with random signs on a sample. It gives a data-dependent generalisation bound.

## The definition

Average the largest correlation between the class and random sign vectors. The expectation is over both the sample and the signs.

## The bound

Generalisation error is at most empirical error plus twice the complexity plus a confidence term. The confidence term shrinks like \(1/\sqrt{n}\).

## The sign vectors

With \(n\) points there are \(2^n\) sign vectors. The empirical estimate samples them instead of enumerating.

To check your understanding, draw the signs, add the complexity and count the vectors.

Rademacher complexity asks whether the class can fit noise.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Rademacher complexity measures fit to noise)

For a class $\mathcal H$ and sample $S$, the empirical Rademacher complexity is $\hat{\mathfrak R}_S(\mathcal H)=E_\sigma\sup_{h\in\mathcal H}\frac1n\sum_i\sigma_ih(x_i)$ with $\sigma_i$ independent signs; with probability $1-\delta$ every $h$ satisfies $R(h)\le\hat R_n(h)+2\hat{\mathfrak R}_S(\mathcal H)+3\sqrt{\log(2/\delta)/(2n)}$.

## Proof

The proof uses McDiarmid's inequality to show the worst-case deviation concentrates, then a symmetrisation argument replaces a second sample by sign flips: the expected sup deviation is at most twice the Rademacher average, because the signs emulate the difference between two samples. Rademacher complexity is distribution-dependent and typically sharper than VC bounds.

## Worked example

**Step 1.** A class of two hypotheses on $n=4$ points, one constant and one matching the signs.
**Step 2.** The sup over the class of $\frac14\sum\sigma_ih(x_i)$ is $\max(0,\frac14\sum\sigma_i)$.
**Step 3.** Averaged over signs, the complexity is about $0.125$.

**Answer.** empirical Rademacher complexity about $0.125$.

**Check.** A singleton class has complexity zero, since the sign average of a fixed vector is zero, which matches the intuition that one hypothesis cannot fit noise.

### Common mistake

using Rademacher complexity for a class that can fit any labelling; the complexity is then 1, the maximum, and the bound is vacuous.
