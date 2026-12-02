# AdamW and decoupled weight decay

Adam adds weight decay to the gradient, so the decay is divided by the adaptive denominator along with everything else. AdamW removes the decay from the gradient and subtracts it from the parameter separately. The two updates agree on a coordinate only when the denominator is one, and which one shrinks a coordinate more depends on that coordinate's gradient history.

## Coupled decay

Write the parameter at step \(t\) as \(\theta_t\), the gradient as \(g_t\), the step size as \(\eta\), the decay coefficient as \(\lambda\), the exponential decay rates as \(\beta_1, \beta_2\), the moment estimates as \(m_t, v_t\), and the stability constant as \(\varepsilon\). The bias-corrected moments are

\[
\hat m_t = \frac{m_t}{1-\beta_1^t}, \qquad \hat v_t = \frac{v_t}{1-\beta_2^t}.
\]

Adam with an \(L_2\) penalty adds \(\lambda \theta_{t-1}\) to the gradient before the moments are formed, which is what "coupled" means: the penalty enters the same running averages as the data gradient. With \(g_t\) already denoting the augmented gradient, the update is

\[
\theta_t = \theta_{t-1} - \eta\,\frac{\hat m_t}{\sqrt{\hat v_t}+\varepsilon}.
\]

In the fixed-denominator approximation, holding \(\hat v_t\) at its current value and ignoring the decay's contribution to the moments, the decay part multiplies the parameter by

\[
1 - \frac{\eta\lambda}{\sqrt{\hat v_t}+\varepsilon}.
\]

The factor is smaller when the denominator is small, so a coordinate with small gradient magnitude is shrunk more, and a coordinate with large gradient magnitude less, by the same coefficient \(\lambda\).

## Decoupled decay

AdamW keeps the moments of the data gradient alone, so \(\hat m_t\) and \(\hat v_t\) no longer contain the penalty. The update is

\[
\theta_t = \theta_{t-1} - \eta\,\frac{\hat m_t}{\sqrt{\hat v_t}+\varepsilon} - \eta\lambda\,\theta_{t-1},
\]

equivalently a multiplication by

\[
(1-\eta\lambda)\left(1 - \frac{\eta\,\hat m_t/(\sqrt{\hat v_t}+\varepsilon)}{\theta_{t-1}}\right)
\]

for the decay part alone, or simply a factor \(1-\eta\lambda\) applied to every coordinate. The decay is now a separate step with no denominator, so it has the same strength on every coordinate and does not interact with the adaptive step.

The forms coincide exactly when \(\sqrt{\hat v_t}+\varepsilon = 1\), which is not a typical value and certainly not implied by the denominator being constant. If the denominator is a constant \(c\), the coupled factor is \(1-\eta\lambda/c\) while the decoupled factor is \(1-\eta\lambda\); these agree only when \(c=1\), or when the coupled coefficient is rescaled to \(\lambda/c\). A constant denominator alone does not make the two algorithms the same.

## The effect

Take a one-step example with \(\eta = 0.1\), \(\lambda = 0.1\), \(\varepsilon = 0\), and suppose the bias-corrected first moment equals the gradient at the first step. For a coordinate whose gradient is \(1\), \(\hat v_1 = 1\), so the coupled decay factor is \(1 - 0.01/1 = 0.99\) and the decoupled factor is also \(0.99\): they agree. For a coordinate whose gradient is \(0.1\), \(\hat v_1 = 0.01\), so the coupled factor is \(1 - 0.01/0.1 = 0.9\), while the decoupled factor stays \(0.99\). The coupled form shrinks that coordinate ten times harder.

So the statement that decoupled decay is always stronger is false: the comparison reverses with the size of the second-moment estimate. What AdamW guarantees is that the decay does not depend on the gradient scale, which is why a large-gradient coordinate is not protected from decay and a small-gradient coordinate is not over-penalised.

Two practical consequences follow from the factors. First, the effective decay in Adam depends on the same quantity that sets the step size, so tuning \(\lambda\) changes the balance between coordinates rather than applying one shrinkage. Second, because \(\eta\) multiplies both the adaptive step and the decay in AdamW, halving the step size halves the decay as well; schedules that change \(\eta\) therefore change the regularisation, which is not true of a fixed \(L_2\) coefficient in a classical method.

## Worked example

Compare decay applied inside Adam and decoupled with \(w=1\), \(\eta=0.1\), decay \(0.01\), and a gradient of \(0\).

**Step 1. Inside Adam.** The decay adds \(0.01\) to the gradient, and the adaptive denominator divides it, so the shrinkage becomes about \(0.1\) per step, far more than \(0.01\).

**Step 2. Decoupled.** The weight is multiplied by \(1-\eta\lambda=0.999\), so the shrinkage is \(0.1\) percent per step.

**Answer.** The decoupled version applies exactly the shrinkage the coefficient names.

**Check.** With a large gradient the adaptive denominator almost cancels the decay in the coupled version, which is why the two regimes differ by gradient magnitude.

## Derivation

Decoupled decay multiplies the weight by \(1-\eta\lambda\) before the adaptive step, which is a proximal step on the quadratic penalty. The coupled form adds \(\lambda w\) to the gradient, and that term is then divided by the second-moment estimate, so the effective decay depends on the gradient scale.

### Common mistake

Tuning the coupled weight decay as if it were a penalty coefficient. Its effect depends on the adaptive denominator, so the same value is not comparable across runs.
