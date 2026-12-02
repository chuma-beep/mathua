# The Forward Pass

**Forward pass:** For layer inputs $a$, compute $z = Wa + b$ then $a' = \sigma(z)$, layer after layer from input to output. It turns data into predictions and into the loss that backpropagation later differentiates.

## Worked: an identity layer

Take $W=[[1, 0], [0, 1]]$ (identity), $b=[0, 0]$, input $x=[2, 3]$, activation $\sigma$ the identity:
1. Multiply: $Wx = [1\cdot 2 + 0\cdot 3,\; 0\cdot 2 + 1\cdot 3] = [2, 3]$.
2. Add the bias: $[2, 3] + [0, 0] = [2, 3]$.
3. Apply $\sigma$: identity leaves $[2, 3]$ unchanged.

So a layer with identity weights and zero bias passes its input through untouched, the base case every deeper computation builds on.

## Worked: a ReLU layer

Take $W=[[1, -1]]$, $b=[0]$, $x=[2, 5]$, $\sigma = \text{ReLU}$:
1. Multiply and add: $z = 1\cdot 2 + (-1)\cdot 5 + 0 = -3$.
2. Apply ReLU: $\max(0, -3) = 0$.
3. The neuron is silent: its output 0 carries no signal to the next layer.

So each layer is just affine map plus pointwise nonlinearity, repeated: the output of one layer is the next layer's input.

## Before backpropagation

The forward pass must finish before gradients exist: predictions feed the loss, the loss feeds the backward sweep. The order is always input, then forward pass, then loss, then backpropagation, then the gradient descent update, never reversed.

## Theorem (a forward pass composes affine maps and nonlinearities)

For an $L$-layer network with $a^0=x$, $z^l=W^la^{l-1}+b^l$ and $a^l=\phi(z^l)$, the output is $a^L$; the cost is $O(\sum_l n_ln_{l-1})$ multiply-adds, dominated by the widest layer.

## Proof

Each layer applies a matrix to the previous activation vector, which costs $n_ln_{l-1}$ products and additions, plus the bias. Composing the layers gives the stated total, and the largest product term dominates when the widths are similar. The nonlinearity is applied elementwise at negligible cost.

## Worked example

**Step 1.** Input 784, hidden 128, output 10.
**Step 2.** First layer $784\cdot128=100{,}352$ weights; second $128\cdot10=1280$.
**Step 3.** Total about $101{,}632$ multiply-adds per example.

**Answer.** $1.02\times10^5$ multiply-adds per forward pass.

**Check.** The first layer accounts for $99\%$ of the work, which is why the input layer dominates in fully connected networks.

### Common mistake

counting only the weights and forgetting the biases; they are negligible in count but must be added per unit.
