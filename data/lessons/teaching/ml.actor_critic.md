# Actor-Critic Methods

**Actor-critic:** An actor holds the policy $\pi_\theta(a|s)$; a critic holds a value baseline $V_w(s)$. Updates follow the advantage $A = Q - V$: the actor climbs advantage, the critic fits values. A2C runs actors synchronously in parallel; DDPG extends the split to continuous actions.

## Worked: one TD error

Take reward $r = 1$, discount $\gamma = 0.9$, next value $V(s') = 10$, current value $V(s) = 8$:
1. Bootstrap the target: $1 + 0.9\cdot 10 = 10$.
2. Subtract the current estimate: $10 - 8 = 2$, the TD error, a one-sample advantage.
3. The critic steps toward 10; the actor raises the taken action's probability in proportion to 2.

So the TD error does double duty: critic loss and actor weight, one number, two updates.

## Worked: advantage over raw return

Take $Q = 7$ for the taken action with $V = 5$ for the state:
1. Advantage: $7 - 5 = 2$, the action beat its state's average by 2.
2. Generalized Advantage Estimation blends multi-step returns to trade bias against variance around this signal.
3. A2C averages such updates over parallel actors synchronously, smoothing the gradient without stale (off-policy) data.

So the critic centers learning: raw returns carry state luck, advantages carry action quality.

## When actions go continuous

Discrete policies output probabilities per action, but continuous control needs densities or deterministic maps: DDPG pairs a deterministic actor with a Q-critic and explores through noise. Use vanilla actor-critic for discrete actions, deterministic variants where actions are continuous.

## Theorem (the critic supplies a bootstrapped baseline)

An actor-critic method updates the policy using the advantage $A(s,a)=r+\gamma V(s')-V(s)$, where the critic estimates $V$; this is a biased but much lower-variance estimate of the advantage than the Monte Carlo return, and the bias vanishes as the critic becomes accurate.

## Proof

The advantage is the difference between the action's value and the state's value, so subtracting the state value as a baseline reduces variance without changing the expectation. Replacing the Monte Carlo return with the one-step reward plus the bootstrapped value introduces a bias equal to the critic's error. The trade between the two is controlled by the number of steps before bootstrapping, or by a mixture as in generalized advantage estimation.

## Worked example

**Step 1.** $r=1$, $\gamma=0.9$, $V(s)=2$, $V(s')=3$.
**Step 2.** The advantage is $1+0.9(3)-2=1.7$.
**Step 3.** The Monte Carlo advantage with return 4 would be $4-2=2$, differing by the critic's error.

**Answer.** advantage $1.7$ from the bootstrapped estimate.

**Check.** If the critic were exact the two estimates would coincide, so the gap measures the critic's bias.

### Common mistake

training the actor on the critic output before the critic has learned anything; the early advantages are noise and the policy degrades.
