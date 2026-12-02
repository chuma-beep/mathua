# Adversarial training

Adversarial training minimises the loss against the worst input perturbation inside a small set. The inner problem is an attack and the outer problem is training, so the method is a minimax problem in the input space.

## The inner attack

A few projected gradient steps find a perturbation that maximises the loss while staying inside the allowed ball. The number of steps trades attack strength against training time.

## The outer objective

The training gradient is taken at the perturbed input rather than at the clean input. The model therefore learns a decision boundary that has margin in the perturbed directions.

## The trade

Robust accuracy on perturbed inputs usually costs clean accuracy. The size of the perturbation set determines both the guarantee and the price, and neither is free.

To check your understanding, allow a small ball, train at the perturbed input and measure clean accuracy.

Adversarial training is a minimax problem whose inner step is a local search, and the perturbation budget is the design variable that sets the trade.

## Worked example

A linear model \(f(x) = wx\) with \(w = 1\), a single example \(x = 0\), label \(y = 1\), squared loss, and perturbation budget \(\epsilon = 0.2\).

**Step 1.** The loss gradient with respect to the input is \(\nabla_x \ell = w(wx - y) = 1 \cdot (0 - 1) = -1\).

**Step 2.** The fast gradient sign attack takes \(\delta = \epsilon \operatorname{sign}(\nabla_x \ell) = -0.2\).

**Step 3.** The perturbed input is \(x + \delta = -0.2\), and the loss becomes \(\tfrac12(-0.2 - 1)^2 = 0.72\), against \(0.5\) at the clean input.

**Step 4.** Training on the perturbed example pushes \(w\) to reduce that larger loss, which is the adversarial training update.

**Answer.** The worst-case perturbation within the budget raises the loss from \(0.5\) to \(0.72\), and the training step uses the perturbed gradient.

**Check.** No perturbation of size at most \(0.2\) produces a larger loss, because the loss is convex in \(x\) and the maximiser over the interval sits at the endpoint in the direction of the gradient.

## Derivation

Adversarial training solves \(\min_w \mathbb{E}\left[\max_{\|\delta\| \le \epsilon} \ell(f_w(x+\delta), y)\right]\). For a smooth loss the inner maximum is attained on the boundary of the ball, and a first-order approximation gives \(\delta = \epsilon \operatorname{sign}(\nabla_x \ell)\) for the infinity norm, or \(\epsilon \nabla_x \ell/\|\nabla_x \ell\|\) for the Euclidean norm. The outer minimisation then uses the gradient at the perturbed point. The procedure is a robust optimisation, and it trades clean accuracy for stability near the data, with the trade-off controlled by \(\epsilon\).

### Common mistake

Generating the perturbation once and reusing it for many epochs. The worst-case direction changes as the weights change, and a stale perturbation trains against a threat that no longer matches the model.
