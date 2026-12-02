# Parallel systems

A parallel system works when at least one component works, so redundancy raises reliability.

## Reliability

For independent components, the failure probability is the product of the component failure probabilities, so reliability is one minus that product.

## Two components

Two parallel components give \(R_1+R_2-R_1R_2\), which is at least each component's reliability.

## Limit

Adding components pushes reliability towards one, but with diminishing returns.

To check your understanding, multiply the failure probabilities, add the reliabilities and add a component.

Parallel systems multiply failure probabilities.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (reliability of a parallel system)

For \(n\) independent components in parallel, each with reliability \(R_i(t)\), the system reliability is
\[
R_{\text{sys}}(t)=1-\prod_{i=1}^{n}\left(1-R_i(t)\right).
\]
With identical exponential components of rate \(\lambda\),
\[
R_{\text{sys}}(t)=1-\left(1-e^{-\lambda t}\right)^{n},
\]
and the system hazard \(h_{\text{sys}}(t)\to0\) as \(t\to\infty\), so the system becomes less failure-prone with age.

## Proof

A parallel system fails only when every component fails. Under independence,
\[
P(\text{system fails})=\prod_{i=1}^{n}P(\text{component }i\text{ fails})
=\prod_{i=1}^{n}\left(1-R_i(t)\right),
\]
so the complement gives the reliability.

For identical exponential components, \(R_i(t)=e^{-\lambda t}\) and \(1-R_i(t)=1-e^{-\lambda t}\). Substituting gives the stated form. Its derivative is
\[
R_{\text{sys}}^{\prime}(t)=n\lambda e^{-\lambda t}\left(1-e^{-\lambda t}\right)^{n-1},
\]
and the hazard is \(R_{\text{sys}}^{\prime}/R_{\text{sys}}\). As \(t\to\infty\) the numerator decays like \(n\lambda e^{-\lambda t}\) while the denominator tends to \(1\), so the hazard tends to zero.

## Worked example

Two identical components with failure rate \(\lambda=0.1\) per hour operate in parallel. Find the system reliability and hazard at \(t=10\) hours.

Here \(e^{-\lambda t}=e^{-1}\approx0.3679\), so
\[
R_{\text{sys}}(10)=1-\left(1-0.3679\right)^{2}
=1-0.6321^{2}=1-0.3996=0.6004.
\]
The hazard is
\[
h_{\text{sys}}(10)=\frac{2(0.1)(0.3679)(0.6321)}{0.6004}
=\frac{0.04651}{0.6004}\approx0.0775
\]
per hour, below the component hazard \(0.1\).

**Answer.** \(R_{\text{sys}}(10)=0.6004\) and \(h_{\text{sys}}(10)\approx0.0775\) per hour.

**Check.** The system reliability exceeds the component reliability \(e^{-1}=0.3679\), as it must. The survival is bounded by one, and the hazard is below the component rate because surviving components make failure less likely. As \(t\to\infty\), \(R_{\text{sys}}\to1\) and \(h_{\text{sys}}\to0\).

### Common mistake

Adding a parallel component does not add a fixed amount of reliability. With component reliability \(0.9\), two components give \(0.99\) and three give \(0.999\); the gain falls from \(0.09\) to \(0.009\). The returns diminish because the remaining failure probability is multiplied by \(1-R_i\) each time.
