# Weak convergence

Weak convergence is convergence tested against every bounded functional. It is coarser than norm convergence and it is often compact where the norm ball is not.

## The weak topology

A net \(x_\alpha\) converges weakly to \(x\) when \(f(x_\alpha) \to f(x)\) for every bounded functional \(f\). The weak topology is the smallest one making every such functional continuous. In a Hilbert space this reads \(\langle x_\alpha, y\rangle \to \langle x, y\rangle\) for every \(y\).

## Weak versus norm

Norm convergence implies weak convergence, never the reverse. In \(\ell^2\) the standard basis vectors \(e_n\) satisfy \(\langle e_n, y\rangle = y_n \to 0\) for every \(y\), so \(e_n \to 0\) weakly. The norms stay at 1, so there is no norm convergence and no norm-convergent subsequence.

## Compactness

A bounded sequence in a reflexive space has a weakly convergent subsequence, by Banach-Alaoglu applied to the closed unit ball of the bidual. In a Hilbert space the unit ball is weakly compact. The sequence \(e_n\) converges weakly to 0 without any subsequence converging in norm, which shows the two topologies differ even on a bounded set.

Weak convergence keeps the limits that compactness promises, and it gives up the norm to keep them.

## Theorem (Weak limits are norm bounded, and strong implies weak)

Let $x_n \rightharpoonup x$ in a Hilbert space, meaning $\langle x_n, y\rangle \to \langle x,y\rangle$ for every $y$. Then $\sup_n\|x_n\| < \infty$, and if $x_n \to x$ in norm then $x_n \rightharpoonup x$.

## Proof

For each $y$ the scalars $\langle x_n, y\rangle$ converge, hence are bounded. So the functionals $T_n(y) = \langle x_n, y\rangle$ are pointwise bounded, and by Banach–Steinhaus $\sup_n\|x_n\| = \sup_n\|T_n\| < \infty$ using the Riesz identification. If $\|x_n - x\| \to 0$ then $|\langle x_n - x, y\rangle| \le \|x_n - x\|\|y\| \to 0$.

## Worked example

Show the standard basis $e_n$ converges weakly to $0$ in $\ell^2$.

**Step 1.** For $y \in \ell^2$, $\langle e_n, y\rangle = y_n$.

**Step 2.** Since $\sum |y_n|^2 < \infty$, the terms satisfy $y_n \to 0$.

**Step 3.** So $\langle e_n, y\rangle \to 0 = \langle 0, y\rangle$ for every $y$.

**Answer.** $e_n \rightharpoonup 0$ weakly.

**Check.** $\|e_n\| = 1$ for all $n$, so the sequence does not converge in norm, confirming that weak convergence is strictly weaker.

### Counterexample

Weak convergence does not give norm convergence, and $e_n$ is the witness: every coordinate functional sees the sequence go to zero, yet the distance between consecutive terms is $\sqrt2$ and the norms stay at $1$. In finite dimensions the two notions coincide, so this gap is a genuinely infinite-dimensional phenomenon.
