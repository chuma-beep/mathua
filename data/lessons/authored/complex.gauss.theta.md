# Theta series of the square lattice

The theta series of the square lattice counts representations of n as a sum of two squares. Its coefficients are the r2 function.

## The series

\(\theta(q)=\sum_{m,n}q^{m^{2}+n^{2}}=\sum_{k\ge0}r_{2}(k)q^{k}\), so each exponent records a squared distance.

## Coefficients

The coefficient of \(q^{k}\) is the number of signed lattice points on the circle of squared radius \(k\).

## Modularity

Under a modular transformation the theta series changes by a factor, which is the first example of a modular form.

To check your understanding, count the terms with small indices, count signed points and state the transformation.

The theta series packages the sum-of-two-squares counts into one generating function.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute the first coefficients of the theta series $\theta(q) = \sum_{z \in \mathbb{Z}[i]} q^{N(z)}$.

**Step 1.** The elements of norm $0$: one, the origin, contributing $1$.

**Step 2.** Norm $1$: the four units, contributing $4q$.

**Step 3.** Norm $2$: $\pm1 \pm i$, four elements, contributing $4q^2$.

**Step 4.** Norm $4$: $\pm2$ and $\pm2i$, four elements, contributing $4q^4$.

**Step 5.** Norm $5$: $\pm2 \pm i$ and $\pm1 \pm 2i$, eight elements, contributing $8q^5$.

**Answer.** $\theta(q) = 1 + 4q + 4q^2 + 4q^4 + 8q^5 + \cdots$.

**Check.** The coefficient of $q^n$ counts representations of $n$ as a sum of two squares, and $r_2(5) = 8$ matches the criterion: $5 = 1 + 4 = 4 + 1$ with all sign and order choices.

## Theorem (Theta series is a modular form)

$\theta(q) = \sum_{m,n \in \mathbb{Z}} q^{m^2 + n^2}$ is a modular form of weight $1$ for the congruence subgroup $\Gamma_0(4)$ with a character, and its coefficients satisfy $r_2(n) = 4(d_1(n) - d_3(n))$, the difference between the counts of divisors congruent to $1$ and $3$ modulo $4$.

## Derivation

The Poisson summation formula applied to the Gaussian $e^{-\pi t(x^2+y^2)}$ shows $\theta$ transforms under $q \mapsto e^{2\pi i \tau}$ with $\tau \mapsto -1/\tau$ up to the factor $\sqrt{\tau/i}$, which is the weight-$1$ transformation law; the level $4$ and character come from the behaviour of the lattice under $\tau \mapsto \tau + 1$. The divisor formula follows by comparing $\theta$ with the Eisenstein series of weight $1$ and level $4$: both are modular forms in a two-dimensional space, and matching the constant term forces equality, whose Fourier coefficients are the divisor counts.
