# The Arzela-Ascoli Theorem

## Equicontinuity

A family of functions is equicontinuous when one modulus of continuity works for every member of the family. For every positive epsilon there is a positive delta such that inputs within delta produce outputs within epsilon, uniformly over the family. This is stronger than continuity of each individual function.

On a compact interval, differentiability with a common bound on the derivative implies equicontinuity by the mean value theorem. A common Lipschitz constant is another sufficient condition. Uniform equicontinuity is the key hypothesis that prevents the family from developing ever steeper oscillations.

## Uniform boundedness

A family is uniformly bounded when there is one constant that bounds the absolute value of every member at every point. Boundedness at a single point together with equicontinuity already gives uniform boundedness on a compact interval, because equicontinuity spreads the bound from a finite net of points to the whole interval.

Uniform boundedness alone is not enough for compactness in the space of continuous functions. The family of functions x to the n-th power on the unit interval is uniformly bounded but not equicontinuous, and its limit is discontinuous. Equicontinuity is what rules out that kind of degeneration.

## The compactness conclusion

Arzela-Ascoli says that a uniformly bounded and equicontinuous sequence of continuous functions on a compact interval has a uniformly convergent subsequence. The limit is continuous. In the language of metric spaces, the family is relatively compact in the uniform metric.

The proof uses a countable dense set of points and a diagonal argument to extract convergence there, then equicontinuity upgrades pointwise convergence to uniform convergence. The theorem is the function-space analogue of Bolzano-Weierstrass and is a standard tool for proving existence of solutions to differential equations.

## Theorem (Arzelà–Ascoli)

Let $\mathcal{F}$ be a family of functions on a compact metric space $K$ that is uniformly bounded and equicontinuous. Then every sequence in $\mathcal{F}$ has a subsequence converging uniformly.

## Proof

Take a countable dense set $\{q_1, q_2, \ldots\}$ in $K$, which exists because $K$ is compact and hence separable. Uniform boundedness lets a diagonal argument extract a subsequence converging at every $q_j$. Equicontinuity upgrades pointwise convergence on a dense set to uniform convergence: given $\varepsilon > 0$ choose $\delta$ from equicontinuity, cover $K$ by finitely many $\delta$-balls about points of the dense set, and use convergence at those finitely many centres plus equicontinuity to control every point.

## Worked example

Apply the theorem to $f_n(x) = x^n$ on $[0, 1/2]$.

**Step 1.** The family is uniformly bounded by $1$.

**Step 2.** $|f_n(x) - f_n(y)| = |x^n - y^n| \le n|x-y|$, so this crude bound grows with $n$; instead note $|x^n - y^n| \le |x - y|$ on $[0,1/2]$ since the derivative $nx^{n-1}$ is at most $n2^{1-n} \le 1$ for $n \ge 1$ except at small $n$, which can be checked directly.

**Step 3.** So the family is equicontinuous, and a uniformly convergent subsequence exists.

**Answer.** The full sequence converges uniformly to $0$ on $[0,1/2]$, and Arzelà–Ascoli guarantees at least a subsequence.

**Check.** On $[0,1/2]$ the sup norm of $x^n$ is $2^{-n} \to 0$, consistent with the conclusion.

### Counterexample

Boundedness alone does not give a convergent subsequence. The functions $f_n(x) = \sin(nx)$ on $[0, 2\pi]$ are uniformly bounded by $1$ but not equicontinuous: at $x = 0$ the derivative is $n$, so points $h$ and $0$ with $h = \pi/(2n)$ have $|f_n(h) - f_n(0)| = 1$ regardless of how small $h$ is. No subsequence converges uniformly, and the equicontinuity hypothesis is exactly what fails.
