# The Leibniz rule for higher derivatives

The Leibniz rule expands the \(n\)-th derivative of a product into a binomial sum. Each term pairs a derivative of one factor with a complementary derivative of the other.

## The term count

The \(n\)-th derivative of a product has \(n+1\) terms. The indices run from zero to \(n\), one for each way to split the order between the factors.

## The coefficient

The coefficient of the term with \(k\) derivatives on the second factor is \(\binom{n}{k}\). The binomial coefficients are symmetric, so the two ends of the sum match.

## The second derivative

For \(n=2\) the rule gives three terms: \(f''g+2f'g'+fg''\). The middle coefficient is two, which is the only case most courses write out in full.

To check your understanding, count the splits, choose the order split and expand three terms.

The product rule generalises to a binomial sum over derivative orders.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The general Leibniz rule)

If \(f\) and \(g\) have \(n\) derivatives at a point, then
\[
(fg)^{(n)}=\sum_{k=0}^{n}\binom{n}{k} f^{(k)}g^{(n-k)},
\]
with \(f^{(0)}=f\) and \(g^{(0)}=g\).

## Proof

The case \(n=1\) is the product rule. Assume the formula for \(n\). Differentiate once more:
\[
(fg)^{(n+1)}=\sum_{k=0}^{n}\binom{n}{k}\left(f^{(k+1)}g^{(n-k)}+f^{(k)}g^{(n-k+1)}\right).
\]
Shift the index in the first sum and combine the coefficient of \(f^{(j)}g^{(n+1-j)}\), which is \(\binom{n}{j-1}+\binom{n}{j}=\binom{n+1}{j}\) by Pascal's identity. The boundary terms match \(\binom{n+1}{0}=\binom{n+1}{n+1}=1\), so the formula holds for \(n+1\).

## Worked example

Find the second derivative of \(x^2e^x\) with the rule. Here \(f=x^2\), \(g=e^x\). Only \(k=0,1,2\) survive because higher derivatives of \(x^2\) vanish:
\[
(x^2e^x)''=\binom{2}{0}x^2e^x+\binom{2}{1}(2x)e^x+\binom{2}{2}(2)e^x
=e^x(x^2+4x+2).
\]

**Answer.** \((x^2e^x)''=e^x(x^2+4x+2)\).

**Check.** Differentiating twice directly, \((x^2e^x)'=e^x(x^2+2x)\), so \((x^2e^x)''=e^x(x^2+2x)+e^x(2x+2)=e^x(x^2+4x+2)\). The two results agree.

### Common mistake

Dropping the binomial coefficients gives \(e^x(x^2+2x+2)\), which is wrong at the middle term. The coefficients count the number of ways the derivatives distribute between the two factors, and they are not all one.
