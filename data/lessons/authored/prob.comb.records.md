# Records of a sequence

A record occurs when a new observation exceeds every earlier one. For independent continuous observations the record indicators are independent.

## Record probability

The \(k\)-th observation is a record with probability \(1/k\), because all orders of the first \(k\) values are equally likely.

## Expected count

The expected number of records among \(n\) observations is the harmonic number \(H_n\).

## Independence

The record indicators are independent, a stronger fact than the product of their probabilities.

To check your understanding, compare the k-th value, sum the probabilities and take two record indicators.

Records are rare in a harmonic pattern.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Expected records)

Let \(X_1,\dots,X_n\) be independent with a continuous distribution, and call
position \(k\) a record when \(X_k>\max(X_1,\dots,X_{k-1})\). The record indicators
are independent, \(\Pr(k\text{ is a record})=1/k\), and the number of records
\(R_n\) satisfies
\[
\mathbb{E}[R_n]=H_n,
\qquad
\operatorname{Var}(R_n)=H_n-H_n^{(2)},
\]
where \(H_n^{(2)}=\sum_{k=1}^n k^{-2}\).

## Proof

By symmetry, each of the \(k!\) orderings of \(X_1,\dots,X_k\) is equally likely,
and exactly \((k-1)!\) of them put the largest value last, so
\(\Pr(k\text{ is a record})=(k-1)!/k!=1/k\). Linearity gives
\(\mathbb{E}[R_n]=\sum_{k=1}^n 1/k=H_n\). For independence, condition on the relative
order of the first \(k\) values. The rank of \(X_{k+1}\) among the first \(k+1\) is
uniform on \(\{1,\dots,k+1\}\) and independent of that order, so the event that
\(X_{k+1}\) is a record is independent of the earlier record indicators. Induction
gives independence of all of them. Then
\[
\operatorname{Var}(R_n)=\sum_{k=1}^n \frac1k\left(1-\frac1k\right)
= H_n-H_n^{(2)}.
\]

## Worked example

Take \(n=5\). The expected count is
\[
H_5 = 1+\frac12+\frac13+\frac14+\frac15 = 2.283333.
\]
The second-order sum is
\[
H_5^{(2)} = 1+\frac14+\frac19+\frac1{16}+\frac1{25} = 1.463611,
\]
so the variance is \(2.283333-1.463611=0.819722\) and the standard deviation is
\(\sqrt{0.819722}=0.9054\).

**Answer.** \(\mathbb{E}[R_5]=2.2833\) and the standard deviation is \(0.9054\).

**Check.** \(1+0.5+0.333333+0.25+0.2=2.283333\), and
\(1+0.25+0.111111+0.0625+0.04=1.463611\); their difference is \(0.819722\).

### Common mistake

Records do not become more frequent as the sequence lengthens. The \(k\)-th
observation is a record with probability \(1/k\), which falls, and the expected
total grows only like \(\ln n\). A linear growth claim confuses the count of records
with the count of observations.
