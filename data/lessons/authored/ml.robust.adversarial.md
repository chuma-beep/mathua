# Adversarial examples

An adversarial example is an input perturbed so that a model changes its prediction. The perturbation is usually small in a chosen norm, so a human sees no difference.

## The perturbation budget

An \(\ell_\infty\) budget of \(\epsilon\) allows every coordinate to move by at most \(\epsilon\). The ball has \(2\epsilon\) side length in each dimension.

## The fast gradient sign method

One step moves every coordinate by \(\epsilon\) in the sign of the gradient. The step costs one backward pass.

## The transfer

Perturbations often transfer between models trained on the same task. Transfer is why an attack need not know the target weights.

To check your understanding, set the norm, take the gradient and attack a surrogate.

Adversarial examples exploit the local sensitivity of a trained model.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the fast gradient sign method perturbs along the loss gradient)

For an input $x$ with label $y$ and loss $\ell$, the perturbation $x'=x+\varepsilon\,\mathrm{sign}(\nabla_x\ell)$ maximises the first-order increase of the loss within the $\ell_\infty$ ball of radius $\varepsilon$, since the gradient direction is the steepest ascent direction and the sign vector attains the bound $\varepsilon\|\nabla_x\ell\|_1$.

## Proof

Linearising the loss, $\ell(x')\approx\ell(x)+\nabla_x\ell^{\mathsf T}(x'-x)$, which is maximised over $\|x'-x\|_\infty\le\varepsilon$ by choosing each coordinate at its extreme with the sign of the corresponding gradient component. The attained increase is $\varepsilon\|\nabla_x\ell\|_1$, which is the dual norm pairing with the $\ell_\infty$ constraint.

## Worked example

**Step 1.** $\varepsilon=0.03$, gradient components $(0.5,-2,1)$.
**Step 2.** The sign vector is $(1,-1,1)$.
**Step 3.** The perturbation is $(0.03,-0.06,0.03)$ and the predicted loss increase is $0.03(3.5)=0.105$.

**Answer.** increase $0.105$ from a perturbation of maximum size $0.03$.

**Check.** At $\varepsilon=0.3$ the predicted increase is $1.05$, which typically flips the prediction entirely.

### Common mistake

evaluating robustness against random noise rather than worst-case perturbations; random noise is far weaker than an optimised attack.
