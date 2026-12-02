# The Berry-Esseen theorem

The Berry-Esseen theorem belongs to probability_theory.limits. This lesson separates the idea into three question families: third moment, rate and sample size. Each section names the object, shows the computation and states how to check the result.

## Third moment

The first family asks for third moment. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Rate

The second family asks for rate. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Sample size

The third family asks for sample size. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the berry-esseen theorem, not just memorised a formula.

## Theorem (Berry-Esseen rate)

Let \(X_1,\dots,X_n\) be independent and identically distributed with mean
\(\mu\), variance \(\sigma^2>0\) and third absolute moment
\(\rho=\mathbb{E}|X_1-\mu|^3<\infty\). If \(F_n\) is the distribution function of
\((S_n-n\mu)/(\sigma\sqrt n)\), then for every \(x\),
\[
\sup_x|F_n(x)-\Phi(x)|\le \frac{C\rho}{\sigma^3\sqrt n},
\]
where \(C\) is an absolute constant; \(C\le0.4748\) is sufficient.

## Proof

The proof compares characteristic functions. Write
\(\varphi(t)=\mathbb{E}[e^{it(X_1-\mu)/\sigma}]\), so that the standardised sum has
characteristic function \(\varphi(t/\sqrt n)^n\). A Taylor expansion with the
third-moment remainder gives
\[
\left|\varphi(u)-\left(1-\frac{u^2}{2}\right)\right|\le \frac{\rho}{6\sigma^3}|u|^3.
\]
Iterating the expansion for the \(n\)-th power shows that the characteristic
function of the standardised sum differs from \(e^{-t^2/2}\) by at most
\(C'\rho/(\sigma^3\sqrt n)\) on a fixed interval \(|t|\le T\). Outside that interval
both characteristic functions are small by integration by parts. The Berry-Esseen
smoothing inequality converts a bound on characteristic functions into a bound on
distribution functions, which yields the stated rate with a universal \(C\).

## Worked example

Take \(X_i\) Bernoulli\((1/2)\), so \(\mu=1/2\), \(\sigma^2=1/4\) and
\[
\rho=\mathbb{E}|X_1-\tfrac12|^3
=\tfrac12\left(\tfrac12\right)^3+\tfrac12\left(\tfrac12\right)^3=\tfrac18.
\]
Then \(\sigma^3=(1/4)^{3/2}=1/8\), so \(\rho/\sigma^3=1\) and the bound is
\(0.4748/\sqrt n\). For \(n=100\) it is \(0.4748/10=0.04748\).

**Answer.** The normal approximation is within \(0.0475\) in distribution function at every
point when \(n=100\).

**Check.** \(\rho=2\cdot(1/2)^4=1/8\) and \(\sigma^3=(0.25)^{1.5}=0.125\), so the ratio is
1; \(0.4748/\sqrt{100}=0.04748\).

### Common mistake

Berry-Esseen gives a uniform bound, not a pointwise error estimate at one
chosen \(x\). The supremum over \(x\) is what the constant controls, so a small bound
does not say that the approximation is equally accurate at the tails, where it is
usually worse. It also requires a finite third moment, which the plain central
limit theorem does not.
