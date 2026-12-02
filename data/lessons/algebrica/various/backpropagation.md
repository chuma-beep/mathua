> Content sourced from [Algebrica](https://algebrica.org/backpropagation/), CC BY-NC 4.0

# Backpropagation

Training a neural network means choosing weights that minimize a loss, and the
gradient of the loss with respect to every weight is needed for each update.
**Backpropagation** computes all of these gradients in one backward sweep by
reusing intermediate results, it is the chain rule, memoized across the
network's computation graph.

## Forward Pass and Loss

Fix the weights and run the network forward: each layer applies its weights,
adds biases, and passes the result through an activation, producing a
prediction \(\hat{y}\). A **loss** \(\ell(\hat{y}, y)\) scores the prediction
against the target, mean squared error for regression, cross-entropy for
classification. The forward pass caches every intermediate value, because the
backward pass will need them.

## Backward Sweep

Starting from \(d\ell\), walk the graph in reverse. At each node, multiply the
incoming gradient by the node's local Jacobian and pass the result to its
predecessors. A weight matrix \(W\) with input \(h\) and output \(o = Wh\)
receives gradient \(dW = (do) h^T\) and passes \(W^T (do)\) backward. One sweep
yields every \(dW\) at cost proportional to a single forward evaluation, 
versus one full evaluation per weight for naive finite differences.

## Gradient Descent Update

With gradients in hand, each weight steps downhill:
\(W \leftarrow W - \eta \, dW\) for learning rate \(\eta\). Repeating
forward-backward-update over minibatches is **stochastic gradient descent**.
Too large an \(\eta\) diverges; too small crawls. Momentum and adaptive
variants (Adam) smooth the trajectory, but every one of them consumes the
gradients backpropagation supplies.

## Theorem (backpropagation is the chain rule applied layer by layer)

With $\delta^L=\nabla_a\ell\odot\phi'(z^L)$ and $\delta^l=(W^{l+1})^{\mathsf T}\delta^{l+1}\odot\phi'(z^l)$, the gradients are $\partial\ell/\partial W^l=\delta^l(a^{l-1})^{\mathsf T}$ and $\partial\ell/\partial b^l=\delta^l$; the cost is the same order as the forward pass.

## Proof

The chain rule gives $\partial\ell/\partial z^l_j=\sum_k\partial\ell/\partial z^{l+1}_k\cdot\partial z^{l+1}_k/\partial z^l_j$, and $\partial z^{l+1}_k/\partial z^l_j=W^{l+1}_{kj}\phi'(z^l_j)$; writing this in matrix form gives the recursion. The weight gradient follows because $z^l=W^la^{l-1}+b^l$ is linear in $W^l$, so the derivative is the outer product of the incoming error with the previous activation.

## Worked example

**Step 1.** One hidden unit, $\phi=\mathrm{id}$, $W^1=2$, $W^2=3$, input 1, target 1, squared loss.
**Step 2.** Forward: $z^1=2$, $a^1=2$, $z^2=6$, loss $(6-1)^2=25$.
**Step 3.** $\delta^2=2(6-1)=10$; $\delta^1=3\cdot10=30$; gradients $\partial W^2=10\cdot2=20$ and $\partial W^1=30\cdot1=30$.

**Answer.** gradients 20 and 30 for the two weights.

**Check.** A step of $0.01$ along the negative gradients lowers the loss from 25 to about $25-0.01(20\cdot2+30\cdot1)=24.3$ to first order, which the next forward pass confirms.

### Common mistake

updating the weights during the backward pass; all gradients must be computed before any weight changes, or the earlier layers use already-modified later weights.
