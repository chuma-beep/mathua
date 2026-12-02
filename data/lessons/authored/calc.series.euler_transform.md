# Euler's transformation of series

Euler's transformation converts an alternating series into a new series built from forward differences. The new series often converges faster, and for geometric terms its sum can be written in closed form.

## Forward differences

For a sequence \(a_n\), the forward difference is \(\Delta a_n=a_n-a_{n+1}\). Higher differences are applied repeatedly. Euler's transformation is
\[
\sum_{n=0}^{\infty}(-1)^n a_n=\sum_{k=0}^{\infty}\frac{\Delta^k a_0}{2^{k+1}}.
\]
The factor \(2^{k+1}\) is the price of replacing the alternating signs by one half at each step.

For a geometric sequence \(a_n=r^n\), the first difference is \((1-r)r^n\). Repeating the operation gives \(\Delta^k a_0=(1-r)^k\). The transformed coefficient is therefore \((1-r)^k/2^{k+1}\).

## Geometric terms

A geometric alternating series has a known sum. Euler's transformation reproduces it. The transformed series is geometric with ratio \((1-r)/2\), so its sum is
\[
\frac{1}{1-(1-r)/2}=\frac{1}{1+r}.
\]
The original alternating geometric series sums to \(1/(1+r)\) as well. The transformation has not changed the value, only the representation.

For \(r=1/2\) the transformed ratio is \(1/4\). For \(r=3/4\) it is \(1/8\). A larger \(r\) makes the transformed series converge faster.

## The harmonic series

For the alternating harmonic series, \(a_n=1/(n+1)\). Its forward differences are \(\Delta^k a_0=1/(k+1)\). The transformed coefficient is
\[
c_k=\frac{1}{(k+1)2^{k+1}}.
\]
The first coefficients are \(1/2\), \(1/8\) and \(1/24\). They decrease rapidly. The transformed series is a practical way to compute the sum, which is \(\ln 2\).

## Worked example

Apply the transformation to the alternating harmonic series, \(a_n=1/(n+1)\). The forward differences at zero are
\[
a_0=1,\quad \Delta a_0=\frac12,\quad \Delta^2a_0=\frac13,\quad \Delta^3a_0=\frac14,
\]
and in general \(\Delta^ka_0=1/(k+1)\), because \(a_n=1/(n+1)\) has the finite differences of the sequence \(1,1/2,1/3,\dots\). The transform reads
\[
\sum_{n\ge 0}\frac{(-1)^n}{n+1}=\sum_{k\ge 0}\frac{1}{(k+1)2^{k+1}}
=\sum_{m\ge 1}\frac{1}{m2^m}=\ln 2.
\]
The transformed series converges geometrically, with ratio one half, while the original converges only like \(1/n\). Four transformed terms give \(0.5+0.125+0.041667+0.015625=0.682292\), within \(0.011\) of \(\ln 2\).

## Derivation

Write the difference operator \(\Delta a_n=a_n-a_{n+1}\), so \(\Delta^ka_0=\sum_{j=0}^{k}(-1)^j\binom{k}{j}a_j\). Then
\[
\sum_{k\ge 0}\frac{\Delta^ka_0}{2^{k+1}}
=\sum_{k\ge 0}\frac{1}{2^{k+1}}\sum_{j=0}^{k}(-1)^j\binom{k}{j}a_j
=\sum_{j\ge 0}(-1)^ja_j\sum_{k\ge j}\binom{k}{j}\frac{1}{2^{k+1}}.
\]
The inner sum is evaluated by the negative binomial identity
\[
\sum_{k\ge j}\binom{k}{j}x^k=\frac{x^j}{(1-x)^{j+1}},
\]
which at \(x=1/2\) gives \(2\). Including the factor \(1/2\) outside the inner sum, the coefficient of \((-1)^ja_j\) is \(1\), so the transformed series equals the original. The manipulation is valid when the original series converges, and the transformed series often converges faster because its terms carry \(2^{-k}\). For a geometric sequence \(a_n=r^n\) the differences are \(\Delta^ka_0=(1-r)^k\), and the transform is a geometric series with ratio \((1-r)/2\), which converges faster than the original whenever \(r>0\).
