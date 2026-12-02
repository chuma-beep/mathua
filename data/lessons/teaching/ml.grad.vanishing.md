# Vanishing and Exploding Gradients

**The problem:** Backpropagation multiplies one local derivative per layer. If those factors are consistently below 1 the product vanishes; if they are consistently above 1 it explodes, and either way the early layers learn badly.

## A product of many derivatives

For a stack of layers the gradient of the loss with respect to an early weight carries a factor from every layer after it. With factors of 0.25, ten layers give $0.25^{10}$, about one millionth; with factors of 2, ten layers give 1024. Depth turns small per-layer effects into exponential ones.

## Worked: a stack of sigmoids

1. Each sigmoid has derivative at most 0.25.
2. A chain of five such layers contributes at most $0.25^5 \approx 0.001$ to the gradient.
3. The earliest layers therefore receive almost no update while the last layers keep learning.

## Remedies: activations, initialization, clipping

ReLU keeps a derivative of 1 on its positive side and 0 elsewhere, so it does not shrink the product the way the sigmoid does. Residual connections give the gradient a short path back to early layers, careful initialization keeps the per-layer scale near 1, normalization stabilises it, and gradient clipping caps the norm when the product explodes.

## Theorem (deep products of Jacobians shrink or explode)

In a network of depth $L$ the gradient with respect to an early layer contains a product of $L$ Jacobians; if their singular values are bounded by $\sigma_{\max}<1$ the gradient decays like $\sigma_{\max}^L$, and with saturating nonlinearities the derivative factors are at most $1/4$ each.

## Proof

The chain rule factors the derivative into one Jacobian per layer, and the norm of a product is at most the product of the norms. For the sigmoid the derivative is $\sigma(1-\sigma)\le1/4$, so even with unit-norm weight matrices the product carries a factor $4^{-L}$; with $L=10$ that is $10^{-6}$. Residual connections and normalisation keep the Jacobian near the identity and avoid the decay.

## Worked example

**Step 1.** Ten sigmoid layers, weights of spectral norm 1.
**Step 2.** The gradient factor is at most $4^{-10}=9.5\times10^{-7}$.
**Step 3.** With residual connections the Jacobian is $I+J$, whose norm stays near 1, so the factor is about 1.

**Answer.** attenuation $9.5\times10^{-7}$ without residuals, roughly 1 with them.

**Check.** The bound is attained for activations near 0.5, which is where a randomly initialised deep sigmoid network sits.

### Common mistake

blaming the learning rate for a vanishing gradient; lowering it makes the early layers learn even more slowly.
