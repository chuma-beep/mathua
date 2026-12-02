# RMSProp

RMSProp divides the gradient by a decaying root-mean-square of recent gradients. It fixes Adagrad's shrinking step on long runs.

## The denominator

A decayed average of squared gradients is updated at every step. Its square root, plus a small constant, divides the gradient, so coordinates with consistently large gradients receive smaller moves.

## The decay

A decay near one gives a long memory and a smooth denominator. A smaller decay reacts faster to recent changes and is more sensitive to spikes in the gradient.

## Comparison with Adagrad

Adagrad accumulates every past square, so its denominator grows without bound and the step decays to zero. RMSProp forgets old squares, so the denominator settles and the step stays usable.

To check your understanding, average squared gradients, choose a long memory and forget old squares.

RMSProp keeps the per-coordinate scaling of Adagrad and adds forgetting, which is what makes it practical for long training runs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Run one RMSProp step on gradient \(2\) with decay \(0.9\), rate \(0.1\), accumulator starting at zero.

**Step 1. Accumulator.** \(v=0.9(0)+0.1(4)=0.4\).

**Step 2. Step.** \(0.1\cdot2/\sqrt{0.4}\approx0.316\).

**Step 3. Repeat.** A second identical gradient gives \(v=0.76\) and a step of \(0.23\), so the effective rate falls as the average grows.

**Answer.** RMSProp normalises by recent magnitude, so a persistently large gradient shrinks the step instead of overshooting.

**Check.** With a tiny gradient \(0.01\) the step is \(0.1\cdot0.01/\sqrt{0.0001}\approx0.1\), the full rate, which is the intended effect.

## Derivation

The denominator is an exponentially weighted root-mean-square of past gradients. Dividing by it approximates a per-coordinate normalisation by curvature, and the decay makes the estimate adapt when the gradient scale changes.

### Common mistake

Leaving the decay at a very small value. The denominator then jumps with each gradient and the steps oscillate instead of settling.
