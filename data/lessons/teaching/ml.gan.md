# Generative Adversarial Networks

**GAN:** A generator $G(z)$ maps noise $z$ to data space while a discriminator $D(x)$ scores real versus fake; training is minimax, with $D$ maximizing $\log D(x) + \log(1-D(G(z)))$ and $G$ minimizing the second term. The discriminator's gradient teaches the generator.

## Worked: one discriminator update

Take one real sample with $D = 0.9$ and one fake with $D = 0.2$:
1. Real term: $\log 0.9 \approx -0.11$, nearly perfect, small push to raise $D$ on real data.
2. Fake term: $\log(1-0.2) = \log 0.8 \approx -0.22$, the fake fools somewhat, push to lower $D$ on fakes.
3. Total objective $\approx -0.33$; ascending it sharpens $D$, and the same backward pass hands $G$ gradients pointing toward more convincing fakes.

So the two networks share one backward pass: $D$ learns to discriminate, $G$ learns through $D$'s eyes.

## Worked: equilibrium

Take training converged with $G$ matching the data distribution exactly:
1. Real and fake samples are indistinguishable, so the best $D$ outputs 0.5 everywhere.
2. At $D = 0.5$ the objective is $\log 0.5 + \log 0.5 \approx -1.39$, and neither player can improve alone, a Nash equilibrium.
3. In practice training hovers near, not at, this point: gradients shrink as $D$ approaches chance.

So the target is precise: generator distribution equal to data, discriminator at chance, any deviation from 0.5 says who is winning.

## When the generator collapses

If $G$ discovers 2 of 10 data modes fool $D$ reliably, it may emit only those: mode collapse, with coverage 0.2 and no pressure to diversify. Wasserstein GANs replace the classifier loss with Earth mover distance for smoother gradients, change the game when the players stall.

## Theorem (the GAN objective is a minimax game)

With generator $G$ and discriminator $D$,
$$\min_G\max_D\;E_{x\sim p_{\text{data}}}\log D(x)+E_{z}\log\bigl(1-D(G(z))\bigr),$$
whose optimum has $D=1/2$ everywhere and $G$ matching the data distribution; for a fixed $G$ the optimal $D$ is $p_{\text{data}}/(p_{\text{data}}+p_g)$.

## Proof

For fixed $G$ the objective is $\int p_{\text{data}}\log D+p_g\log(1-D)$, maximised pointwise at $D=p_{\text{data}}/(p_{\text{data}}+p_g)$. Substituting back gives $2\,\mathrm{JSD}(p_{\text{data}}\|p_g)-\log4$, which is minimised exactly when the two distributions coincide. At that point $D=1/2$ everywhere.

## Worked example

**Step 1.** At a point where $p_{\text{data}}=0.8$ and $p_g=0.2$.
**Step 2.** Optimal $D=0.8/1.0=0.8$.
**Step 3.** Substituting gives $0.8\log0.8+0.2\log0.2=-0.5004$, against $-\log2=-0.6931$ at equality.

**Answer.** $D=0.8$ at that point, with the objective $0.193$ above its minimum.

**Check.** The gap to $-\log2$ is exactly twice the Jensen-Shannon divergence, which vanishes only when the distributions agree.

### Common mistake

training $D$ to optimality at every step in practice; the gradient to $G$ then vanishes and the generator stops improving.
