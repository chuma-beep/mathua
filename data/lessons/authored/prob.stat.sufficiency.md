# Sufficient statistics

A statistic is sufficient when the conditional distribution of the sample given the statistic does not depend on the parameter.

## Factorisation

The Fisher-Neyman criterion factors the likelihood into a term depending on the sample only through the statistic and a term free of the parameter.

## Examples

For a Bernoulli sample the sum of successes is sufficient, and for a normal sample the pair of sample mean and sample variance is sufficient.

## Meaning

A sufficient statistic carries all the information about the parameter that the sample holds.

To check your understanding, write the likelihood, count Bernoulli successes and condition on the statistic.

Sufficiency is about information, not about size.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Fisher-Neyman factorisation)

A statistic \(T(X)\) is sufficient for \(\theta\) if and only if the joint density or mass function factors as
\[
f(x;\theta)=g\left(T(x),\theta\right)h(x),
\]
where \(g\) depends on \(x\) only through \(T(x)\) and \(h\) does not depend on \(\theta\).

## Proof

Suppose \(T\) is sufficient, so the conditional law of \(X\) given \(T(X)=t\) does not depend on \(\theta\). Write
\[
f(x;\theta)=P_\theta(T=t)\,P\left(X=x\mid T=t\right).
\]
The first factor depends on \(x\) only through \(t=T(x)\) and on \(\theta\); the second is free of \(\theta\). This is the factorisation with \(g(t,\theta)=P_\theta(T=t)\) and \(h(x)=P(X=x\mid T=t)\).

Conversely, suppose the factorisation holds. For two parameter values \(\theta\) and \(\theta'\),
\[
\frac{f(x;\theta)}{f(x;\theta')}
=\frac{g(T(x),\theta)}{g(T(x),\theta')},
\]
which depends on \(x\) only through \(T(x)\). Hence the conditional distribution of \(X\) given \(T\) is the same under \(\theta\) and \(\theta'\), so \(T\) is sufficient.

## Worked example

Let \(X_1,X_2,X_3\) be Bernoulli with unknown \(p\). Show that \(T=\sum_iX_i\) is sufficient, and compute \(P(X=(1,0,1)\mid T=2)\).

The joint mass function is
\[
p^{\sum x_i}(1-p)^{3-\sum x_i}
=p^{T(x)}(1-p)^{3-T(x)}.
\]
This is already of the form \(g(T(x),p)h(x)\) with \(h(x)=1\), so \(T\) is sufficient.

Given \(T=2\), the three samples with two successes are equally likely, each with probability \(p^{2}(1-p)\). Hence
\[
P\left(X=(1,0,1)\mid T=2\right)=\frac{p^{2}(1-p)}{3p^{2}(1-p)}=\frac13,
\]
which does not depend on \(p\).

**Answer.** \(T=\sum_iX_i\) is sufficient, and \(P(X=(1,0,1)\mid T=2)=1/3\).

**Check.** The conditional probability is independent of \(p\), which is the defining property of sufficiency. The factorisation has \(g(t,p)=p^{t}(1-p)^{3-t}\) and \(h(x)=1\). The conditional distribution is uniform over the \(\binom{3}{2}=3\) samples with two successes.

### Common mistake

A sufficient statistic need not be unbiased or equal to the parameter estimate. For a uniform sample on \((0,\theta)\), the maximum \(X_{(n)}\) is sufficient and biased, with expectation \(n\theta/(n+1)\). Sufficiency says the statistic keeps all the information about \(\theta\); it says nothing about bias.
