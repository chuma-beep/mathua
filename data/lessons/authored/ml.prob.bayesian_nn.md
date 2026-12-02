# Bayesian neural networks

A Bayesian neural network puts a distribution over weights instead of a point estimate. Predictions average over that distribution, so the model reports uncertainty as well as a value.

## The posterior over weights

The posterior is proportional to the likelihood times the prior. It is intractable for any network with a hidden layer.

## Predictive averaging

The predictive distribution averages the network output over posterior weight samples. A Monte Carlo estimate uses \(m\) samples.

## Uncertainty

Aleatoric uncertainty comes from the noise model. Epistemic uncertainty comes from the spread of the posterior and shrinks with more data.

To check your understanding, write Bayes' rule, average over samples and separate the two kinds.

Bayesian neural networks turn weight fitting into posterior inference.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a Bayesian neural network represents uncertainty over weights)

Placing a prior $p(w)$ over the network weights and approximating the posterior $p(w\mid\mathcal D)$ gives a predictive distribution $p(y\mid x,\mathcal D)=\int p(y\mid x,w)p(w\mid\mathcal D)dw$, whose variance decomposes into the spread of the mean predictions across posterior samples (epistemic) plus the average observation noise (aleatoric).

## Proof

The predictive distribution is the posterior expectation of the likelihood, by the sum and product rules. The law of total variance applied to $y$ given $w$ splits $\mathrm{Var}(y\mid x)$ into $E_w[\mathrm{Var}(y\mid x,w)]+\mathrm{Var}_w[E(y\mid x,w)]$, the noise term and the uncertainty about which weights are right. Epistemic uncertainty shrinks with more data; aleatoric does not.

## Worked example

**Step 1.** Two posterior weight samples predict 1.0 and 3.0, with observation noise 0.5.
**Step 2.** Mean prediction 2.0, epistemic variance $(1)^2=1.0$.
**Step 3.** Total variance $1.0+0.25=1.25$.

**Answer.** prediction $2.0$ with total variance $1.25$, of which $1.0$ is epistemic.

**Check.** Averaging more posterior samples reduces the Monte Carlo error but not the epistemic variance, which is a property of the posterior itself.

### Common mistake

treating the softmax output of a standard network as a calibrated uncertainty; it reflects neither the weight uncertainty nor the noise model.
