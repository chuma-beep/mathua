# Adam Optimizer Details

**Adam:** Track a first moment $m$ (mean gradient, momentum) and second moment $v$ (mean squared gradient, RMSProp-style scale), bias-correct both, and update $w \leftarrow w - \eta\hat{m}/(\sqrt{\hat{v}}+\epsilon)$. Defaults $\beta_1 = 0.9$, $\beta_2 = 0.999$, $\epsilon = 10^{-8}$: adaptive step per weight.

## Worked: the first update

Take first step $t = 1$ with gradient $g = 2$, $m = 0$, $v = 0$, $\eta = 0.1$:
1. Update moments: $m = 0.9\cdot 0 + 0.1\cdot 2 = 0.2$; $v = 0.999\cdot 0 + 0.001\cdot 4 = 0.004$.
2. Bias-correct (early averages start at zero): $\hat{m} = 0.2/(1-0.9) = 2$; $\hat{v} = 0.004/(1-0.999) = 4$.
3. Step: $0.1\cdot 2/(\sqrt{4}+\epsilon) = 0.1$, the correction recovered the true gradient scale exactly.

So bias correction matters early: without it the first step would use $m = 0.2$ raw and crawl at a tenth of the intended size.

## Worked: why moments adapt

Take gradients alternating $+5, -5$ across valley walls with steady $+0.3$ downhill:
1. The first moment averages the walls to near zero while the 0.3 accumulates, momentum damps oscillation, keeps descent.
2. The second moment records wall variance $\approx 25$, so wall steps scale by $1/5$ while the downhill direction scales larger.
3. Each weight thus gets its own effective rate $\eta/\sqrt{v}$: steep noisy directions throttled, quiet steady ones promoted.

So Adam is momentum plus per-weight normalization: direction from $m$, step size from $v$.

## When Adam is not the answer

The adaptive scaling can generalize worse than plain SGD with momentum on some vision tasks, and the $\epsilon$ placement matters at low precision. Default to Adam for fast prototyping and sparse gradients; switch to tuned SGD where final generalization dominates.

## Theorem (Adam combines momentum with a second-moment estimate and bias correction)

Adam keeps $m_k=\beta_1m_{k-1}+(1-\beta_1)g_k$ and $v_k=\beta_2v_{k-1}+(1-\beta_2)g_k^2$, corrects $\hat m=m_k/(1-\beta_1^k)$, $\hat v=v_k/(1-\beta_2^k)$, and updates $w\leftarrow w-\eta\hat m/(\sqrt{\hat v}+\varepsilon)$; for a constant gradient the step is exactly $\eta$.

## Proof

Both recursions start at zero, so after $k$ steps $m_k=(1-\beta_1^k)$ times the true mean for a constant gradient; dividing by $1-\beta_1^k$ removes the initialisation bias, and the same for $v$. Then $\hat m=g$ and $\hat v=g^2$, giving a step of $\eta g/|g|=\eta$ up to $\varepsilon$, independent of the gradient magnitude. That scale invariance is the reason Adam is robust to poorly scaled objectives.

## Worked example

**Step 1.** $g=1$, $\beta_1=0.9$, $\beta_2=0.999$, $\eta=0.001$.
**Step 2.** $m_1=0.1$, $v_1=0.001$; $\hat m=1$, $\hat v=1$; step $0.001$.
**Step 3.** $m_2=0.19$, $v_2=0.001999$; $\hat m=0.19/0.19=1$, $\hat v=0.001999/0.001999=1$; step $0.001$.

**Answer.** a constant step of $0.001$ for a constant gradient.

**Check.** Without bias correction the first step would be $0.1/\sqrt{0.001}=3.16$ times too large, which is the failure the correction prevents.

### Common mistake

using Adam with a large $\eta$ and no warm-up; the first steps are still larger than the asymptote when the gradient varies, and the bias correction only fixes the constant case exactly.
