# Cesaro summation

Cesaro summation assigns a value to some divergent series by averaging their partial sums. It extends ordinary summation without contradicting it.

## Averaging partial sums

Let \(s_n\) be the partial sums of a series. The Cesaro means are \(\sigma_n = (s_0 + s_1 + \dots + s_n)/(n+1)\). For Grandi's series \(1 - 1 + 1 - 1 + \dots\) the partial sums alternate between 1 and 0, and the averages tend to \(1/2\). The series is given the value \(1/2\).

## Regularity

If a series converges to \(s\), its Cesaro means also converge to \(s\). Take \(1/2 + 1/4 + 1/8 + \dots\), whose partial sums are \(1 - 2^{-n}\). The average of the first \(n\) partial sums is \(1 - (1 - 2^{-n})/n\), which tends to 1. Averaging never changes a convergent sum.

## Divergent series made summable

Some divergent series become summable. Where Abel summation also applies, the two values agree. The Fourier series of a jump function converges in the Cesaro sense at the jump, to the midpoint of the two one-sided limits. Fejer's theorem is exactly this statement for continuous functions.

Cesaro summation replaces a limit of terms with a limit of averages, and the average is often the more stable object.

## Theorem (Cesàro means inherit the limit)

If $x_n \to L$ then the Cesàro means $\sigma_n = \frac{1}{n}\sum_{k=1}^{n} x_k$ also converge to $L$. The converse fails.

## Proof

Let $\varepsilon > 0$ and choose $N$ with $|x_k - L| < \varepsilon/2$ for $k > N$. For $n > N$,
$\sigma_n - L = \frac{1}{n}\sum_{k \le N}(x_k - L) + \frac{1}{n}\sum_{k > N}(x_k - L)$.
The first sum is a fixed number $C$ divided by $n$, so it is below $\varepsilon/2$ for $n > 2|C|/\varepsilon$; the second is below $\varepsilon/2$ in absolute value by the choice of $N$. Hence $|\sigma_n - L| < \varepsilon$.

## Worked example

Compute the Cesàro means of $x_n = (-1)^{n+1}$, that is $1, -1, 1, -1, \ldots$

**Step 1.** The partial sums are $1$ for odd $n$ and $0$ for even $n$.

**Step 2.** So $\sigma_n = 1/n$ for odd $n$ and $0$ for even $n$.

**Step 3.** Both branches tend to $0$.

**Answer.** $\sigma_n \to 0$, although $x_n$ does not converge.

**Check.** $\sigma_{100} = 0$ and $\sigma_{101} = 1/101 \approx 0.0099$, so the means settle at $0$ while the terms keep oscillating with amplitude $1$.

### Counterexample

The converse is false, and the alternating sequence is the witness: its Cesàro means converge to $0$ while the sequence itself has no limit. Averaging smooths oscillation away, which is why summability methods can assign values to divergent series; it also means a convergent Cesàro mean says nothing about convergence of the original sequence.
