# Latent variable models

A latent variable model explains observations through unobserved factors. Marginalising those factors couples the data and makes the likelihood intractable in most interesting cases.

## The marginal likelihood

The likelihood integrates the joint over the latent variables. The integral has no closed form once the model is nonlinear.

## Parameter counting

A model with latent dimension \(d\) and observation dimension \(m\) has a parameter count that grows with both. That count sets the capacity of the model.

## Inference

Expectation-maximisation or variational inference fills the gap left by the intractable integral. Both alternate between inferring the latents and updating the parameters.

To check your understanding, write the integral, count the parameters and run an E step.

Latent variables buy structure at the price of an integral.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (latent variable models marginalise the hidden state)

With observed $x$ and latent $z$, the likelihood is $p(x)=\int p(x\mid z)p(z)dz$, which is generally intractable; the posterior $p(z\mid x)$ is needed for inference, and the model is identifiable only if distinct parameters give distinct observed distributions.

## Proof

The integral defines the marginal, and for nonlinear $p(x\mid z)$ it has no closed form, which is why variational or sampling approximations are used. Identifiability fails when a symmetry of the model, such as permuting the components of a mixture, leaves the marginal unchanged, so parameters cannot be recovered from data alone.

## Worked example

**Step 1.** A mixture of two Gaussians with swapped labels.
**Step 2.** Both parameter settings give the same density for every $x$.
**Step 3.** The likelihood is identical, so the labels are not identifiable from data.

**Answer.** a label-switching symmetry leaves the likelihood invariant.

**Check.** Any statistic of the parameters that is symmetric in the labels is identifiable; the individual means are not.

### Common mistake

interpreting the components of a fitted mixture as real groups; the ordering is arbitrary and may swap between runs.
