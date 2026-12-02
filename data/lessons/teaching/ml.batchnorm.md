# Batch Normalization

**Batch norm:** For a mini-batch with mean $\mu$ and variance $\sigma^2$, replace each activation $x$ by $\hat{x} = (x-\mu)/\sqrt{\sigma^2+\epsilon}$, then apply learnable scale and shift $y = \gamma\hat{x} + \beta$. Normalize first, restore capacity after.

## Worked: normalizing one batch

Take a layer input batch $[1, 3, 5]$ with $\gamma = 1$, $\beta = 0$:
1. Mean: $\mu = (1+3+5)/3 = 3$.
2. Variance: $((1-3)^2 + 0 + (5-3)^2)/3 = 8/3 \approx 2.67$.
3. Standardize: $\hat{x} = ([1, 3, 5]-3)/\sqrt{2.67} \approx [-1.22, 0, 1.22]$, mean 0, variance 1.

So each layer sees stable inputs regardless of how earlier weights drift: mean 0 and variance 1, by construction, every batch.

## Worked: test time without batches

Take inference on a single example, where batch statistics do not exist:
1. During training, track running averages of $\mu$ and $\sigma^2$ across batches.
2. At test time, normalize with those frozen running averages, never the test batch.
3. Keep the learned $\gamma, \beta$: the layer still scales and shifts, just with population statistics.

So batch norm behaves differently in train and test modes: batch statistics while training, running averages at inference, using test-batch statistics leaks information across examples.

## When normalization stabilizes

Standardized inputs tolerate higher learning rates and tame internal covariate shift: gradients neither explode on huge activations nor vanish on tiny ones. The $\gamma, \beta$ pair guarantees no loss of expressiveness, with $\gamma = \sigma$ and $\beta = \mu$ the layer recovers the identity.

## Theorem (batch normalisation standardises layer inputs)

For a minibatch, $\hat z=(z-\mu_B)/\sqrt{\sigma_B^2+\varepsilon}$ and $y=\gamma\hat z+\beta$; during training the batch statistics are used and running averages are accumulated, and at inference the running averages are used instead.

## Proof

Subtracting the batch mean and dividing by the batch standard deviation makes each pre-activation have zero mean and unit variance over the batch, independent of the scale of the incoming weights. The learnable $\gamma,\beta$ restore representational power. Because the output of a training example depends on the other examples in its batch, the layer has a regularising effect, and the inference pass must use fixed statistics to be deterministic.

## Worked example

**Step 1.** Batch activations $1,3,5,7$: mean $4$, variance $5$.
**Step 2.** Normalised values $-1.342,-0.447,0.447,1.342$.
**Step 3.** With $\gamma=2,\beta=1$ the outputs are $-1.683,0.106,1.894,3.683$.

**Answer.** normalised values summing to zero with unit variance, then rescaled by $\gamma,\beta$.

**Check.** The normalised set has mean 0 and variance 1 by construction, so the check is immediate from the arithmetic.

### Common mistake

using batch statistics at inference time; predictions then depend on the other examples in the batch, which is wrong for deployment.
