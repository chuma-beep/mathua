# Bernoulli numbers

## The generating function

The Bernoulli numbers are the coefficients in \(x/(e^x-1) = \sum B_n x^n/n!\). Expanding both factors around zero fixes them one at a time: \(B_0 = 1\) from the constant term, then \(B_1 = -1/2\) from the coefficient of \(x\). The series converges for \(|x| < 2\pi\), the distance to the nearest pole.

## The first Bernoulli numbers

The first values are \(B_0 = 1\), \(B_1 = -1/2\), \(B_2 = 1/6\), \(B_4 = -1/30\) and \(B_6 = 1/42\). The expansion gives \(x/(e^x-1) = 1 - x/2 + x^2/12 - x^4/720 + \cdots\), so \(B_2 = 2!/12 = 1/6\) and \(B_4 = -4!/720 = -1/30\), matching the list.

## Odd terms vanish

Every odd Bernoulli number past the first is zero. The reason is that \(x/(e^x-1) + x/2 = (x/2)\coth(x/2)\) is an even function, so no odd powers survive. The recurrence \(\sum_{k=0}^{n}\binom{n+1}{k}B_k = 0\) confirms it: at \(n = 3\) the equation \(1 - 2 + 1 + 4B_3 = 0\) forces \(B_3 = 0\).

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

The recurrence \(\sum_{k=0}^{m}\binom{m+1}{k}B_k=0\) for \(m\ge 1\) determines the numbers in order. With \(B_0=1\) and \(B_1=-1/2\), take \(m=2\):
\[
\binom{3}{0}B_0+\binom{3}{1}B_1+\binom{3}{2}B_2=1+3\left(-\frac12\right)+3B_2=0,
\]
so \(B_2=1/6\). Take \(m=3\):
\[
1+4\left(-\frac12\right)+6\left(\frac16\right)+4B_3=1-2+1+4B_3=0,
\]
so \(B_3=0\). Take \(m=4\): \(1+5(-1/2)+10(1/6)+10(0)+5B_4=0\), which gives \(B_4=-1/30\). The numbers feed the power-sum formula
\[
\sum_{k=1}^{n}k^2=\frac{1}{3}\left(B_3(n+1)-B_3\right)=\frac{n(n+1)(2n+1)}{6},
\]
checked at \(n=2\): \(1+4=5\) and \(2\cdot 3\cdot 5/6=5\).

## Derivation

Start from the generating function \(x/(e^x-1)=\sum_{n\ge 0}B_nx^n/n!\) and multiply by \((e^x-1)/x=\sum_{m\ge 0}x^m/(m+1)!\):
\[
\left(\sum_{k\ge 0}\frac{B_kx^k}{k!}\right)\left(\sum_{m\ge 0}\frac{x^m}{(m+1)!}\right)=1.
\]
The coefficient of \(x^m\) for \(m\ge 1\) is
\[
\sum_{k=0}^{m}\frac{B_k}{k!}\frac{1}{(m-k+1)!}=0.
\]
Multiply by \((m+1)!\):
\[
\sum_{k=0}^{m}\binom{m+1}{k}B_k=0.
\]
This triangular system solves for \(B_m\) because the \(k=m\) term has coefficient \(m+1\). Setting \(B_0=1\) and solving gives \(B_1=-1/2\). For odd \(m\ge 3\), compare
\[
\frac{x}{e^x-1}+\frac{x}{2}=\frac{x}{2}\coth\frac{x}{2},
\]
which is an even function, so the coefficients of odd powers above the first vanish. The series converges for \(|x|<2\pi\), the distance from zero to the nearest pole at \(x=\pm 2\pi i\).
