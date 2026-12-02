# Asymptotic series

An asymptotic series approximates a function as a parameter becomes small or large. The error is smaller than the last retained term in the limit.

## Asymptotic expansion

The series is ordered by decreasing size as the parameter tends to a limit. Each term is smaller than the previous one in that limit. The series need not converge.

## Leading term

The leading term controls the first approximation. Its coefficient is the limit of the function divided by the leading power. Keeping more terms improves the approximation in the asymptotic sense.

## Error order

The error after truncation is of the order of the next term. This is weaker than convergence but useful for approximation. A divergent asymptotic series can still give accurate numerical values.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Worked example

The exponential integral \(E_1(x)=\int_x^\infty e^{-t}t^{-1}\,dt\) has the asymptotic expansion
\[
E_1(x)\sim \frac{e^{-x}}{x}\left(1-\frac{1}{x}+\frac{2}{x^2}-\frac{6}{x^3}+\cdots\right).
\]
At \(x=10\) the prefactor is \(e^{-10}/10=4.539993\times 10^{-6}\). The bracket through the \(1/x^4\) term is
\[
1-0.1+0.02-0.006+0.0024=0.9164,
\]
giving \(4.16045\times 10^{-6}\). The true value is \(E_1(10)=4.156969\times 10^{-6}\), so the error is \(3.48\times 10^{-9}\). The first omitted term is \(120/x^5=0.0012\) in relative size, which is \(5.45\times 10^{-9}\) in absolute size, and the error does lie below it.

## Derivation

Integrate by parts with \(u=1/t\) and \(dv=e^{-t}dt\):
\[
E_1(x)=\frac{e^{-x}}{x}-\int_x^\infty\frac{e^{-t}}{t^2}\,dt
=\frac{e^{-x}}{x}-\frac{e^{-x}}{x^2}+2\int_x^\infty\frac{e^{-t}}{t^3}\,dt.
\]
After \(n\) steps,
\[
E_1(x)=\frac{e^{-x}}{x}\sum_{k=0}^{n-1}\frac{(-1)^k k!}{x^k}+(-1)^n n!\int_x^\infty\frac{e^{-t}}{t^{n+1}}\,dt.
\]
The remainder is bounded in size by \(n!e^{-x}/x^{n+1}\), the next term of the series. For fixed \(x\) the ratio of consecutive terms is \(k/x\), which is below one only while \(k<x\); beyond that the terms grow, so the series diverges for every \(x\). The expansion is asymptotic in the sense that for each fixed \(n\),
\[
\lim_{x\to\infty}x^n\left(E_1(x)-\frac{e^{-x}}{x}\sum_{k=0}^{n-1}\frac{(-1)^k k!}{x^k}\right)=0,
\]
which is exactly the statement that the error is smaller than the last retained term. Truncating before the smallest term gives the best approximation.
