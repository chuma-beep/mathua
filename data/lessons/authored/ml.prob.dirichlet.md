# Dirichlet priors

A Dirichlet distribution is a prior over probability vectors. Each component has a Gamma marginal, and the total concentration controls how far the vector strays from its mean.

## The parameter vector

A Dirichlet on \(k\) categories has \(k\) positive parameters. The sum of the parameters is the concentration.

## The mean

Component \(i\) has mean \(\alpha_i/\alpha_0\), where \(\alpha_0\) is the total concentration. The means sum to one by construction.

## Conjugacy

Multinomial observations add to the corresponding parameters. The posterior stays Dirichlet, which is why the prior is convenient for topic models.

To check your understanding, count the parameters, compute the mean and add the counts.

The Dirichlet is the natural prior for weights that must sum to one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Dirichlet distribution is conjugate to the categorical)

For $\theta\sim\mathrm{Dir}(\alpha)$ with $\alpha_k>0$, the density on the simplex is proportional to $\prod_k\theta_k^{\alpha_k-1}$, the mean is $\alpha_k/\alpha_0$ with $\alpha_0=\sum\alpha$, and after observing counts $n_k$ the posterior is $\mathrm{Dir}(\alpha+n)$.

## Proof

Multiplying the Dirichlet density by the categorical likelihood $\prod_k\theta_k^{n_k}$ adds the exponents, giving $\prod_k\theta_k^{\alpha_k+n_k-1}$, which is again Dirichlet with the stated parameter. The mean follows from the normalising constant, which is a ratio of gamma functions, and the marginal of one component is Beta with the same two parameters.

## Worked example

**Step 1.** $\alpha=(1,1,1)$ gives uniform mean $(1/3,1/3,1/3)$.
**Step 2.** $\alpha=(6,3,1)$ gives mean $(0.6,0.3,0.1)$.
**Step 3.** Observing counts $(3,0,1)$ gives posterior $\alpha'=(9,3,2)$ and mean $(0.643,0.214,0.143)$.

**Answer.** posterior mean $(0.643,0.214,0.143)$.

**Check.** The total count $4$ is added to $\alpha_0=10$, giving $14$, and each mean is the updated parameter over 14.

### Common mistake

using a uniform prior with $\alpha=0$; the density is then improper and the posterior can be improper for some data.
