# Lp spaces

An Lp space consists of measurable functions whose p-th power is integrable. The Lp norm measures their size.

## The Lp norm

On a finite sequence, the Lp norm is the p-th root of the sum of the p-th powers. The l1 norm is the sum of absolute values. The l-infinity norm is the maximum absolute value.

## The p equals 2 case

The l2 norm is the Euclidean length. Its square is the sum of the squared components. This is the Hilbert-space case and the most geometric one.

## Finite sequence spaces

On a finite set, every Lp space is a finite-dimensional normed space. The dimension is the number of points. Completeness and equivalence of norms follow from finite dimension.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (The spaces $\ell^p$ are nested)

For $1 \le p < q \le \infty$, every sequence in $\ell^p$ lies in $\ell^q$, so $\ell^p \subseteq \ell^q$, and the inclusion is strict.

## Proof

Let $x \in \ell^p$ with $\|x\|_p = 1$ after scaling. Split the index set into those $n$ with $|x_n| \le 1$ and the rest. On the first part $|x_n|^q \le |x_n|^p$, so the sum is at most $1$; on the second part there are at most finitely many terms of size above $1$, each contributing at most $\|x\|_p^p = 1$. So $\sum |x_n|^q \le 1 + $ a finite number of unit contributions, and more simply $\|x\|_q \le \|x\|_p$ for $q = \infty$ and $\|x\|_q^q \le \|x\|_p^p$ in general. Strictness: the sequence $x_n = n^{-1/p}$ satisfies $\sum |x_n|^q = \sum n^{-q/p} < \infty$ because $q/p > 1$, while $\sum |x_n|^p = \sum 1/n = \infty$.

## Worked example

Check that $x_n = n^{-3}$ lies in $\ell^1$ and hence in every $\ell^q$.

**Step 1.** $\sum n^{-3} = \zeta(3) \approx 1.202$.

**Step 2.** Since $\ell^1 \subseteq \ell^q$ for every $q > 1$, the sequence lies in all of them.

**Step 3.** The $\ell^2$ norm is $\sqrt{\sum n^{-6}} = \sqrt{\zeta(6)} = \sqrt{\pi^6/945} \approx 1.017$.

**Answer.** The sequence lies in every $\ell^q$, with $\|x\|_2 \approx 1.017 \le \|x\|_1 \approx 1.202$.

**Check.** The inequality $\|x\|_2 \le \|x\|_1$ is confirmed numerically, and it holds because $\ell^2$ is the smaller space with the larger norm on it.

### Counterexample

The reverse inclusion fails, and the boundary sequence shows why. Take $p = 1$ and $q = 2$ with $x_n = 1/n$. Then $\sum 1/n^2 = \pi^2/6$ converges while $\sum 1/n$ diverges, so $x \in \ell^2 \setminus \ell^1$. No amount of decay at rate $1/n$ suffices for summability, which is the sharp threshold described by the integral test.
