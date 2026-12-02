# Stirling's approximation

## The approximation

Stirling's approximation is \(n! \approx \sqrt{2\pi n}\,(n/e)^n\). At \(n = 10\) the factors are 7.9267 and 453999, giving about 3,598,700 against the exact 3,628,800. The relative error is under one percent and falls as \(n\) grows, so the formula is a tool for large \(n\).

## Where the constants come from

The constant \(\sqrt{2\pi}\) comes from the central binomial coefficient, where the Wallis product supplies the factor \(\pi\). The \(1/e\) comes from comparing consecutive factorials: the ratio \((n+1)!/n! = n+1\) must match the ratio of the approximation, which forces the base \(e\). The first correction is a factor \(1 + 1/(12n)\), about 0.0083 at \(n = 10\).

## Counting digits

Digit counts follow from logarithms. The number of digits of \(n!\) is one more than the floor of \(\log_{10}(n!)\). Stirling gives \(n\log_{10}(n/e) + \frac{1}{2}\log_{10}(2\pi n)\). At \(n = 100\) this is \(156.57 + 1.40 = 157.97\), so \(100!\) has 158 digits. The exact count agrees.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

At \(n=10\) the approximation is
\[
\sqrt{20\pi}\left(\frac{10}{e}\right)^{10}
=7.926655\times 453999.4=3598696,
\]
against \(10!=3628800\). The relative error is \(0.83\%\), and it falls as \(n\) grows. Including the first correction \(1+1/(12n)=1.008333\) gives \(3628685\), within \(0.0032\%\) of the exact value. The approximation is useful not because it is exact but because the relative error is small and controlled; for \(n=100\) the uncorrected formula is already within \(0.08\%\).

## Derivation

Apply Euler-Maclaurin to \(f(x)=\ln x\):
\[
\sum_{k=1}^{n}\ln k=\int_1^n\ln x\,dx+\frac{\ln1+\ln n}{2}+\frac1{12}\left(\frac1n-1\right)+O\left(\frac1{n^2}\right).
\]
The integral is \(n\ln n-n+1\), so
\[
\ln n!=n\ln n-n+\frac12\ln n+C+\frac{1}{12n}+O\left(\frac1{n^2}\right)
\]
for a constant \(C\) that the expansion alone does not determine. Exponentiating gives
\[
n!\sim e^C\sqrt n\left(\frac ne\right)^n.
\]
The constant is fixed by Wallis's product,
\[
\lim_{n\to\infty}\frac{2^{4n}(n!)^4}{((2n)!)^2(2n+1)}=\pi,
\]
which forces \(e^C=\sqrt{2\pi}\). Hence \(n!\sim\sqrt{2\pi n}(n/e)^n\), and the next term in the exponentiation produces the correction factor \(1+1/(12n)\). The series in powers of \(1/n\) is asymptotic, not convergent: for fixed \(n\) the terms eventually grow, so it must be truncated.
