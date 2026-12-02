# Signed measures

A signed measure takes values of either sign while staying countably additive. The Jordan decomposition splits it into two ordinary measures.

## Positive and negative parts

Every signed measure is a difference \(\nu = \nu^+ - \nu^-\) of two positive measures, at least one of them finite. For the density \(f(t) = t - 1/2\) on \([0,1]\), the positive part integrates \(f\) where it is positive and the negative part integrates \(-f\) where it is negative.

## Hahn decomposition

The space splits into a positive set \(P\) and a negative set \(N\) with \(\nu \ge 0\) on subsets of \(P\) and \(\nu \le 0\) on subsets of \(N\). For \(f(t) = t - 1/2\) the split is at \(1/2\). Each part has measure \(1/8\), and the total mass of the interval is 0.

## Total variation

The total variation is \(|\nu| = \nu^+ + \nu^-\). Here it is \(1/4\), even though \(\nu([0,1]) = 0\). The variation measures movement rather than net value, which is why a density that goes up and comes back has positive variation.

A signed measure carries a direction, and the Hahn decomposition finds the two directions and the variation totals them.

## Theorem (Hahn decomposition)

Let $\nu$ be a signed measure on a measurable space, taking at most one infinite value. Then there is a partition $X = P \cup N$ with $\nu(E) \ge 0$ for $E \subseteq P$ and $\nu(E) \le 0$ for $E \subseteq N$.

## Proof

Assume $\nu$ is finite to fix ideas, and let $c = \sup\{\nu(E)\} < \infty$ and choose $E_n$ with $\nu(E_n) \to c$. Discarding negative parts, one constructs an increasing sequence whose union $P$ satisfies $\nu(P) = c$ and contains no set of negative measure: if $A \subseteq P$ had $\nu(A) < 0$, then $\nu(P \setminus A) = c - \nu(A) > c$, contradicting the definition of $c$. Setting $N = X \setminus P$ gives the decomposition. The general case follows by exhausting and applying the finite result on each piece.

## Worked example

Decompose $\nu(E) = \int_E (x - 1)\,dx$ on $[0,2]$.

**Step 1.** The density $x - 1$ is negative on $[0,1)$ and positive on $(1,2]$.

**Step 2.** Take $N = [0,1]$ and $P = (1,2]$.

**Step 3.** Then $\nu(P) = 1/2$ and $\nu(N) = -1/2$, so $|\nu|([0,2]) = 1$.

**Answer.** The Hahn decomposition is $P = (1,2]$ and $N = [0,1]$, with total variation $1$.

**Check.** The two parts have opposite signs and their measures sum to $0 = \nu([0,2])$, as required for a partition.

### Counterexample

Uniqueness fails, which is why the theorem is stated as existence. For $\nu = 0$ every set $P$ gives a valid decomposition with $N = X \setminus P$. Only the decomposition of the total variation $|\nu|$ is unique, and even then only up to null sets, so no canonical choice of $P$ exists.
