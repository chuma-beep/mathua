# Recurrent Neural Networks

**RNN:** For a sequence, keep a hidden state updated as $h_t = \tanh(W_{hh}h_{t-1} + W_{xh}x_t + b)$: the same weights $W_{hh}, W_{xh}$ reused every step. Memory persists because each state feeds the next.

## Worked: unrolling three steps

Take inputs $x_1, x_2, x_3$ with initial state $h_0 = 0$, $W_{hh} = 0.5$, $W_{xh} = 1$, $b = 0$:
1. $h_1 = \tanh(0.5\cdot 0 + 1\cdot x_1)$: with $x_1 = 1$, $h_1 = \tanh(1) \approx 0.76$.
2. $h_2 = \tanh(0.5\cdot 0.76 + x_2)$: with $x_2 = 0$, $h_2 = \tanh(0.38) \approx 0.36$, the past lingers, halved.
3. $h_3 = \tanh(0.5\cdot 0.36 + x_3)$: with $x_3 = -1$, $h_3 = \tanh(-0.82) \approx -0.68$, new input plus fading memory.

So unrolling turns recurrence into a deep feedforward net with tied weights: same function $f$ applied at every step, memory carried by $h_t$.

## Worked: gradients vanish

Take backpropagation through 10 steps where each Jacobian scales gradients by 0.5:
1. One step back multiplies by 0.5; two steps by $0.5^2 = 0.25$.
2. Ten steps give $0.5^{10} \approx 0.001$, the first input's influence nearly gone.
3. Long dependencies therefore train glacially: the signal decays exponentially with distance.

So vanilla RNNs remember recent steps and forget distant ones, the vanishing gradient, quantified as repeated multiplication below 1.

## When gates are needed

LSTMs fix the decay with input, forget, and output gates that let gradients flow unscaled down a cell state. Use gated cells (LSTM, GRU) for long-range dependencies; plain recurrence suffices only for short histories.

## Theorem (recurrent networks share parameters across time)

With $h_t=\phi(W_hh_{t-1}+W_xx_t+b)$, the same matrices are applied at every step, so the parameter count is independent of sequence length and the gradient through time is a product of Jacobians $\prod_t\partial h_t/\partial h_{t-1}$.

## Proof

Unrolling the recurrence shows that the output at step $T$ depends on $h_0$ through a composition of $T$ maps, so the chain rule gives the product of $T$ Jacobians. Each Jacobian contains $W_h$ multiplied by the derivative of the nonlinearity; when the singular values of $W_h$ are below one the product decays exponentially, and above one it grows, which is the vanishing and exploding gradient mechanism.

## Worked example

**Step 1.** Hidden size 64, input size 32, one layer.
**Step 2.** Parameters $64\cdot64+64\cdot32+64=6208$, independent of the sequence length.
**Step 3.** With $\|W_h\|_2=0.9$ and $T=100$, the gradient factor is $0.9^{100}=2.7\times10^{-5}$.

**Answer.** 6208 parameters; gradient attenuated by $2.7\times10^{-5}$ over 100 steps.

**Check.** At $\|W_h\|=1.1$ the factor becomes $1.1^{100}=1.4\times10^{4}$, the exploding case.

### Common mistake

truncating backpropagation through time and expecting the model to learn long-range dependencies; the truncation window is an upper bound on the dependency length it can see.
