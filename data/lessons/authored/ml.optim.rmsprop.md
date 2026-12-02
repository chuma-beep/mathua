# RMSProp optimization

## The decayed average

RMSProp keeps a decayed average of squared gradients. The average gives more weight to recent gradients and less to old ones. The decay rate controls how quickly the memory fades.

The square root of the average scales the gradient. A large average produces a smaller update, which stabilizes training.

## The update

The update is the learning rate times the gradient divided by the square root of the decayed average. The parameter moves opposite the gradient.

A small constant is often added inside the square root to avoid division by zero. The structure of the update is the same with or without it.

## Comparing with AdaGrad

AdaGrad accumulates every squared gradient, so its denominator grows without bound. RMSProp forgets old gradients, so its denominator can shrink and its updates can remain useful.

The decay rate is the main difference. A decay near one remembers longer, while a smaller decay reacts faster to recent gradients.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (RMSprop replaces the sum with a decaying average)

RMSprop keeps $v_k=\rho v_{k-1}+(1-\rho)g_k^2$ and updates $w\leftarrow w-\eta g/\sqrt{v_k+\varepsilon}$, so the scale adapts to the recent gradient magnitude instead of the whole history and the step no longer decays to zero.

## Proof

The recursion is an exponential moving average with mean lag $1/(1-\rho)$, so $v$ tracks the recent second moment. For a constant gradient $v\to g^2$, giving an effective step $\eta$ regardless of the gradient size; for a coordinate whose gradient has recently shrunk, $v$ shrinks too and the step grows back. This is exactly the behaviour Adagrad lacks.

## Worked example

**Step 1.** $\rho=0.9$, constant gradient 1, $\eta=0.001$.
**Step 2.** $v_1=0.1$, step $0.001/\sqrt{0.1}=0.00316$.
**Step 3.** $v_2=0.19$, step $0.001/\sqrt{0.19}=0.00229$, and $v\to1$ with step $0.001$.

**Answer.** the step settles at $\eta=0.001$ once $v\to1$.

**Check.** The early steps are larger because $v$ starts below $g^2$, which is the warm-up effect the moving average produces.

### Common mistake

omitting $\varepsilon$; a coordinate whose gradient has been exactly zero gives $v=0$ and a division by zero.
