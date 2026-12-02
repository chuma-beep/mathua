# Adaptive step sizes

Adagrad divides each coordinate's step by the square root of its accumulated squared gradients. Frequently used coordinates slow down.

## The accumulator

The accumulator adds the square of each gradient coordinate. The step for a coordinate is the base step times the gradient divided by the square root of the accumulator.

## The effect

A coordinate with a large history takes small steps, which suits sparse features. The accumulator only grows, so the step eventually becomes very small.

## A scalar case

In one dimension the accumulated step after many equal gradients is the base step divided by the square root of the count. That is a diminishing schedule produced automatically.

To check your understanding, update the accumulator, explain a slowed coordinate and take equal gradients.

Adagrad is a per-coordinate step size learned from the gradient history.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Run three Adagrad steps on a constant gradient of \(2\), with rate \(0.5\).

**Step 1. First step.** The accumulated square is \(4\), so the step is \(0.5\cdot2/\sqrt4=0.5\).

**Step 2. Second step.** The accumulated square is \(8\), so the step is \(0.5\cdot2/\sqrt8=0.354\).

**Step 3. Third step.** The accumulated square is \(12\), so the step is \(0.5\cdot2/\sqrt{12}=0.289\).

**Answer.** The steps shrink even though the gradient is unchanged, because the denominator grows.

**Check.** After \(100\) steps the step is about \(0.05\), so the progression is slow but still moving, and a coordinate that has seen tiny gradients retains a large effective step.

## Derivation

The update divides by the root of the accumulated squared gradient, which approximates the curvature along each coordinate. It is a diagonal approximation to the Hessian's square root, so the effective step is normalised by how much each coordinate has been moving.

### Common mistake

Leaving Adagrad on for a long run. The accumulator never decays, so the step decays to zero and learning stops even though the problem is not solved.
