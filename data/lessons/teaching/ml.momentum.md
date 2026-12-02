# Momentum and Adam Optimization

**Plain gradient descent:** $w_{t+1}=w_t-\eta g_t$. It stalls in flat regions and zigzags in narrow valleys.

**Momentum:** Keep a velocity $v$ that accumulates past gradients,

$$v_{t+1}=\beta v_t + g_t, \quad w_{t+1}=w_t-\eta v_{t+1}$$

**Adam:** Combines momentum with adaptive per-parameter scaling from squared gradients,

$$m_{t+1}=\beta_1 m_t+(1-\beta_1)g_t,\; v_{t+1}=\beta_2 v_t+(1-\beta_2)g_t^2,\; w_{t+1}=w_t-\eta \frac{m_{t+1}}{\sqrt{v_{t+1}}+\epsilon}$$

## Accelerating Through Terrain

### Momentum's Memory
$\beta\in[0,1)$ controls memory: $\beta=0.9$ gives horizon $\approx10$ steps, carrying the optimizer through flat spots and damping oscillations.

### Adam's Adaptation
Each weight gets its own effective learning rate $\eta/\sqrt{v}$, so sparse or steep directions are normalized, speeding convergence without manual scheduling.

## Example

Loss valley: gradient alternates $+5,-5$ across walls with $+0.3$ downhill. Plain SGD zigzags; momentum averages $\pm5$ to near zero on walls while 0.3 accumulates, moving steadily downhill. Adam rescales walls further for faster descent.

## Theorem (momentum accumulates a velocity)

With $v_{k+1}=\beta v_k+g_k$ and $w_{k+1}=w_k-\eta v_{k+1}$, a constant gradient yields the steady velocity $g/(1-\beta)$, so the effective step is $\eta/(1-\beta)$; oscillating components cancel because their contributions alternate in sign.

## Proof

At a fixed point of the velocity recursion $v=\beta v+g$ gives $v=g/(1-\beta)$, and the weight update is $\eta$ times that. Solving the recursion explicitly, $v_k=\sum_{j\le k}\beta^{k-j}g_j$, so the current gradient is weighted with a geometric window of mean length $1/(1-\beta)$; directions that alternate sign are averaged away, which is the oscillation damping.

## Worked example

**Step 1.** $\beta=0.9$, constant gradient 1, $\eta=0.1$.
**Step 2.** Velocities $1,1.9,2.71$, approaching $10$.
**Step 3.** Steady step $0.1\cdot10=1$ instead of $0.1$.

**Answer.** effective step 1, ten times the plain gradient step.

**Check.** The formula $1/(1-0.9)=10$ matches the ratio of the steady step to $\eta g$, and the velocity reaches $2.71$ within three steps, most of the way.

### Common mistake

using momentum with a large step size and then observing divergence; the effective rate is $\eta/(1-\beta)$, so $\eta$ must be reduced by that factor.
