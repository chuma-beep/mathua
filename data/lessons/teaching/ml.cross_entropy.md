# Cross-Entropy Loss

**Cross-entropy loss:** For true label $y$ in $\{0, 1\}$ and predicted probability $\hat{y}$, $\text{CE} = -y\log\hat{y} - (1-y)\log(1-\hat{y})$: the negative log-probability assigned to the truth. Here $\log$ means the natural logarithm, $\ln$. For one-hot $y$ over classes, $\text{CE} = -\sum_c y_c \log \hat{y}_c$.

## Worked: one confident prediction

Take true label 1, prediction 0.8:
1. Only the $y=1$ term survives: $\text{CE} = -\log 0.8$.
2. Evaluate: $-\log 0.8 \approx 0.22$.
3. Sharpen to prediction 0.95 and the cost falls to about 0.05, reward for calibrated confidence.

So cross-entropy reads off surprise: likely truth costs little, unlikely truth costs much.

## Worked: confident and wrong

Take true label 1, prediction 0.1:
1. Score it: $\text{CE} = -\log 0.1 \approx 2.30$, ten times the cost of predicting 0.8.
2. Push to 0.01 and the cost doubles again to about 4.61; as $\hat{y} \to 0$ the loss grows without bound.
3. Compare MSE on the same pair: $(0.1-1)^2 = 0.81$, bounded no matter how confident the error.

So cross-entropy punishes confident mistakes far harder than squared error, which is why classification trains on it: probabilities, not distances.

## When cross-entropy misleads

On noisy or mislabeled data the unbounded penalty chases bad labels: one flipped label with prediction 0.99 pays about 4.61 and drags the boundary. Label smoothing or noise-robust losses cap that pull, use cross-entropy where labels are trusted.

## Theorem (binary cross entropy is the negative log likelihood of a Bernoulli model)

For label $y\in\{0,1\}$ and predicted probability $p$,
$$\ell(y,p)=-\bigl[y\log p+(1-y)\log(1-p)\bigr],$$
whose gradient with respect to the logit $z=\mathrm{logit}(p)$ is $p-y$; it is convex in $z$.

## Proof

Substituting $p=\sigma(z)$ and differentiating: $\frac{d\ell}{dz}=-\frac{y}{\sigma(z)}\sigma'(z)+\frac{1-y}{1-\sigma(z)}\sigma'(z)$. Using $\sigma'=\sigma(1-\sigma)$ makes the two terms $-y(1-\sigma)+(1-y)\sigma=p-y$. The second derivative is $p(1-p)>0$, so the loss is convex in the logit, which is why logistic regression has a unique optimum.

## Worked example

**Step 1.** $y=1$, $p=0.9$: $\ell=-\log0.9=0.10536$.
**Step 2.** $p=0.5$: $\ell=0.69315$; $p=0.1$: $\ell=2.30259$.
**Step 3.** Gradient at $p=0.9$ is $0.9-1=-0.1$, small because the prediction is nearly right.

**Answer.** $\ell=0.105$ at $p=0.9$, rising to $2.303$ at $p=0.1$.

**Check.** The loss is minimised at $p=y$ and diverges as $p\to1-y$, which is the behaviour a proper scoring rule needs.

### Common mistake

clipping probabilities to avoid $\log0$ without noting the change; the clipped model is no longer the same likelihood.
