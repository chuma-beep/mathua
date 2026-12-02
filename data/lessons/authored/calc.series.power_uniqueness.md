# Uniqueness of power series coefficients

## Equal series and equal coefficients

If two power series agree on an interval around the centre, their coefficients agree term by term. The geometric series \(1/(1-x) = 1 + x + x^2 + \cdots\) forces every coefficient to be 1. Any other series equal to the same function on the interval from -1 to 1 must therefore have \(a_0 = 1\), \(a_1 = 1\) and \(a_2 = 1\).

## Differentiating at the centre

Differentiating \(n\) times and setting \(x = 0\) isolates one coefficient: \(a_n = f^{(n)}(0)/n!\). For \(f(x) = e^{2x}\) this gives \(a_3 = 8/6 = 4/3\), matching the expansion \(1 + 2x + 2x^2 + (4/3)x^3 + \cdots\). The centre matters, since the same function expanded at 1 has different coefficients.

## Consequences

Uniqueness turns functional identities into coefficient identities. From \(1/(1-x)^2 = \sum (n+1)x^n\) the coefficient of \(x^3\) is 4, so the series for \((1-x)^{-2}\) is fixed without any division. The same move solves recurrences, because a generating function expanded two ways must agree at every power of \(x\).

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Suppose a power series \(\sum a_nx^n\) equals \(1/(1-x)\) for every \(x\) in \((-1,1)\). Setting \(x=0\) gives \(a_0=1\). Divide by \(x\) and let \(x\to 0\): the quotient is \(a_1+a_2x+\cdots\), while \((1/(1-x)-1)/x=1/(1-x)\to 1\), so \(a_1=1\). Repeating the division gives \(a_2=1\), then \(a_3=1\), and every coefficient is one. The geometric series is therefore the only power series representing that function on the interval. For \(f(x)=e^{2x}\), the same argument gives \(a_n=f^{(n)}(0)/n!=2^n/n!\), so \(a_3=8/6=4/3\).

## Derivation

Let \(h(x)=\sum a_nx^n=0\) for \(|x|<R\). At \(x=0\) every term but the constant vanishes, so \(a_0=0\). For \(x\ne 0\),
\[
\frac{h(x)}{x}=a_1+a_2x+a_3x^2+\cdots
\]
is a power series with the same radius, and it equals zero for \(0<|x|<R\). It is continuous at zero, being a power series, so \(a_1=\lim_{x\to0}h(x)/x=0\). Repeat: after \(k\) divisions, \(h(x)/x^k=a_k+a_{k+1}x+\cdots\), and continuity gives \(a_k=0\). Hence all coefficients vanish. If two series \(\sum a_nx^n\) and \(\sum b_nx^n\) agree on an interval, their difference is a power series equal to zero there, so \(a_n=b_n\) for every \(n\). The identity \(a_n=f^{(n)}(0)/n!\) follows by differentiating the series \(n\) times at zero, which is legitimate inside the radius. Uniqueness is what makes Taylor coefficients well defined: a function has at most one power series about a given centre.
