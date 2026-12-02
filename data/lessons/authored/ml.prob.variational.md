# Variational inference

Variational inference replaces an intractable posterior with the closest member of a simpler family. Closeness is measured by the Kullback-Leibler divergence, and the evidence lower bound turns minimisation into maximisation.

## The evidence lower bound

The bound is the expected log likelihood minus the divergence to the prior. Both terms are expectations under the approximate posterior.

## The gap

The difference between the log evidence and the bound is the divergence from the approximation to the true posterior. That gap is non-negative.

## Optimisation

Gradients of the bound are estimated by sampling from the approximation. The reparameterisation trick moves the randomness out of the parameters.

To check your understanding, name the two terms, state the gap and sample the approximation.

Variational inference trades exactness for a bound that can be optimised.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the evidence lower bound trades fit against divergence)

For a variational family $q$, $\log p(x)=E_q[\log p(x,z)-\log q(z)]+\mathrm{KL}(q\|p(z\mid x))$, so the first term, the ELBO, is a lower bound on the log evidence, with equality when $q$ is the exact posterior.

## Proof

Write $\log p(x)=\log\int p(x,z)dz$ and multiply inside the logarithm by $q(z)/q(z)$; Jensen's inequality gives $\log p(x)\ge E_q[\log(p(x,z)/q(z))]$. The gap is exactly the KL divergence because $\log p(x)-E_q[\log(p/q)]=E_q[\log(p(z\mid x)/q(z))]$, and a KL divergence is nonnegative and zero only at equality of the distributions.

## Worked example

**Step 1.** A model with $E_q[\log p(x,z)]=-2$ and entropy $E_q[-\log q]=1$.
**Step 2.** The ELBO is $-1$.
**Step 3.** If the true log evidence is $-0.5$, the gap is $0.5=\mathrm{KL}$.

**Answer.** ELBO $-1$ against log evidence $-0.5$.

**Check.** The gap is nonnegative, and a tighter family would raise the ELBO toward $-0.5$.

### Common mistake

maximising the ELBO and reporting it as the log likelihood; the bound is not tight and the gap is unknown.
