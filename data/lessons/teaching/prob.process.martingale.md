# Martingales

**Martingale:** a sequence whose next value, given the whole past, has conditional expectation equal to the present value, the mathematical model of a fair game.

## The conditional-mean property

For a martingale the best forecast of tomorrow given everything known today is today's value. Taking expectations of the defining identity shows that the mean is constant over time, so a martingale has no drift. This is the precise sense in which a fair game offers no advantage.

## Examples

A symmetric random walk is a martingale, because each step has mean zero. The square of a symmetric walk is not, but subtracting the number of steps restores the property, since the second moment grows exactly linearly. Building a martingale out of a process is often the first step in proving a limit theorem about it.

## Optional stopping

The optional stopping theorem says that stopping a martingale at a suitable random time does not change its mean. The conditions matter: without boundedness or integrability the conclusion can fail, which is why the theorem is a common source of errors. Gambling systems that look profitable usually violate exactly these conditions.

## Theorem (convex functions of martingales)

Let \((M_n)\) be a martingale with respect to a filtration \((\mathcal{F}_n)\), and let \(\varphi\) be convex with \(E|\varphi(M_n)|<\infty\) for every \(n\). Then \((\varphi(M_n))\) is a submartingale:
\[
E\left[\varphi(M_{n+1})\mid\mathcal{F}_n\right]\ge\varphi(M_n).
\]

## Proof

Conditional Jensen's inequality states that for a convex \(\varphi\) and an integrable random variable \(Z\),
\[
\varphi\left(E[Z\mid\mathcal{G}]\right)\le E\left[\varphi(Z)\mid\mathcal{G}\right].
\]
Apply it with \(Z=M_{n+1}\) and \(\mathcal{G}=\mathcal{F}_n\). The martingale property gives \(E[M_{n+1}\mid\mathcal{F}_n]=M_n\), so
\[
\varphi(M_n)=\varphi\left(E[M_{n+1}\mid\mathcal{F}_n]\right)
\le E\left[\varphi(M_{n+1})\mid\mathcal{F}_n\right].
\]
The integrability assumption makes both sides well defined.

## Worked example

Let \(M_n\) be the symmetric random walk started at zero. Show that \(M_n^{2}-n\) is a martingale.

Write \(M_{n+1}=M_n+\xi_{n+1}\) with \(\xi_{n+1}=\pm1\) equally likely and independent of \(\mathcal{F}_n\). Then
\[
E[M_{n+1}^{2}\mid\mathcal{F}_n]
=M_n^{2}+2M_nE[\xi_{n+1}]+E[\xi_{n+1}^{2}]
=M_n^{2}+1.
\]
Hence
\[
E[M_{n+1}^{2}-(n+1)\mid\mathcal{F}_n]=M_n^{2}+1-n-1=M_n^{2}-n.
\]

**Answer.** \(M_n^{2}-n\) is a martingale, so \(E[M_n^{2}]=n\), which recovers the variance of the walk.

**Check.** At \(n=0\) the value is \(M_0^{2}-0=0\), and the expectation stays zero at every \(n\). Directly, \(E[M_n^{2}]=\operatorname{Var}(M_n)=n\), so \(E[M_n^{2}-n]=0\).

### Common mistake

A martingale has constant expectation, but it need not return to its starting value. The product of independent variables that equal \(2\) or \(0\) with probability one half each is a martingale with mean \(1\) that converges to \(0\) almost surely. Constant expectation does not prevent the paths from drifting away; it only prevents the average from doing so.
