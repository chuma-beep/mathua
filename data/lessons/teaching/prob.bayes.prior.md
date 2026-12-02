# Bayes' Theorem with Priors

**Bayes' theorem:** For a hypothesis $H$ and evidence $E$ with positive probability, $P(H \mid E) = P(E \mid H)P(H)/P(E)$. The factor $P(H)$ is the prior and the result is the posterior.

## Prior, likelihood, posterior

The prior encodes what is believed before the evidence. The likelihood $P(E \mid H)$ says how well the hypothesis explains the evidence. Bayes' theorem combines them into the posterior, the revised belief. The denominator $P(E)$ is the total probability of the evidence, computed by summing the likelihood times the prior over the possible hypotheses.

## Worked: two boxes

Two boxes are equally likely. Box one holds three red marbles out of four, box two holds one out of four. A red marble is drawn. The two equal priors cancel, so the posterior for box one is $(3/4)/((3/4) + (1/4)) = 3/4$. The evidence has shifted the belief from one half to three quarters.

## The law of total probability

The denominator of Bayes' theorem is the law of total probability: if the hypotheses partition the space, then $P(E)$ is the sum of $P(E \mid H_i)P(H_i)$ over the partition. This identity turns a hard unconditional probability into a weighted average of easy conditional ones, and it is the reason the posterior over a partition automatically sums to one.

## Theorem (Bayes' rule for densities)

Let \(\theta\) have prior density \(\pi\) and let \(X\) have conditional density \(f(x\mid\theta)\). If the marginal
\[
m(x)=\int f(x\mid\theta)\pi(\theta)\,d\theta
\]
is finite and positive, then the posterior density
\[
\pi(\theta\mid x)=\frac{f(x\mid\theta)\pi(\theta)}{m(x)}
\]
is a probability density, and it is the conditional density of \(\theta\) given \(X=x\).

## Proof

The posterior is non-negative because both factors are. Integrating over \(\theta\),
\[
\int\pi(\theta\mid x)\,d\theta=\frac{\int f(x\mid\theta)\pi(\theta)\,d\theta}{m(x)}=\frac{m(x)}{m(x)}=1,
\]
so it is a density. For any Borel set \(A\),
\[
P(\theta\in A\mid X=x)=\frac{\int_A f(x\mid\theta)\pi(\theta)\,d\theta}{m(x)}=\int_A\pi(\theta\mid x)\,d\theta,
\]
which is exactly the defining property of the conditional density. The denominator is the joint density of \((\theta,X)\) evaluated at \(x\) after integrating out \(\theta\), so this is the standard conditional density formula with the roles of parameter and data exchanged.

### Common mistake

The normalising constant \(m(x)\) may not be dropped. The function \(\theta\mapsto f(x\mid\theta)\pi(\theta)\) is not a density until it is divided by its integral. Writing "the posterior is proportional to the likelihood times the prior" is correct only as a statement about the kernel; the proportionality constant is data dependent.
