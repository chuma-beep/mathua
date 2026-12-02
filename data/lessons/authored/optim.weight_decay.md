# Weight decay as a constraint

Weight decay can be read as a penalty or as a projection. The two readings agree in the simplest case and diverge once the step is adaptive.

## The penalty view

Adding a squared norm to the objective produces a gradient term proportional to the parameters. The strength of the shrink then depends on how the optimiser scales that term.

## The projection view

Shrinking the parameters by a fixed factor at each step is a soft projection towards the origin. It is independent of the gradient and therefore of the adaptive denominator.

## Choosing the strength

The decay rate sets the time scale on which a parameter without gradient signal returns to zero. It should be slow compared with learning and fast compared with the run length.

To check your understanding, add a squared norm, shrink by a factor and set a time scale.

Separating the two views makes it clear why decoupled decay is preferred with adaptive methods and why the same coefficient behaves differently under plain gradient descent.

## Worked example

Compare weight decay as a penalty and as a projection on \(w=1\) with \(\eta=0.1\), \(\lambda=0.01\), gradient \(0\).

**Step 1. Penalty view.** The objective gains \(\tfrac{\lambda}{2}w^2\), so the gradient is \(0.01\cdot1=0.01\) and the step is \(-0.001\).

**Step 2. Projection view.** Multiply by \(1-\eta\lambda=0.999\), giving \(0.999\), the same result.

**Step 3. Note the agreement.** A quadratic penalty and a multiplicative shrink coincide for small steps.

**Answer.** Both readings give \(0.999\), and they diverge only when the adaptive denominator is involved.

**Check.** With \(\eta\lambda\ge1\) the projection would flip the sign, which is why the step must be small relative to the decay.

## Theorem

Gradient descent on a quadratic penalty is the same as multiplying the weight by \(1-\eta\lambda\) for small \(\eta\lambda\). The equivalence fails for adaptive methods, because the penalty gradient is divided by the moment estimate while the multiplicative form is not.

### Common mistake

Assuming the two forms are interchangeable in every optimiser. They agree only where the update is a plain scaled gradient.
