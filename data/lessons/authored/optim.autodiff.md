# Automatic differentiation

Automatic differentiation computes exact derivatives of a program by applying the chain rule to each operation. It is neither symbolic nor numerical: it propagates derivative values through the same code that computes the function.

## Forward and reverse

Forward mode carries a derivative with each value and costs a constant multiple per input direction. Reverse mode records the computation and propagates adjoints backward, costing one pass for a scalar output regardless of input count.

## The graph

The recorded graph is a sequence of elementary operations with known local derivatives. The chain rule composes them, and the result is exact up to floating-point rounding.

## Memory against time

Reverse mode needs the intermediate values, so memory grows with the depth of the computation. Checkpointing trades recomputation for memory and is the standard remedy for deep graphs.

To check your understanding, carry derivatives forward, compose local derivatives and store intermediates.

Automatic differentiation gives exact derivatives at a cost that depends on the direction count and on the memory allowed for the recorded graph.

## Worked example

Compute the derivative of \(f(x,y) = xy + \sin x\) with respect to \(x\) at \((x,y) = (0,1)\) by reverse-mode automatic differentiation.

**Step 1.** Forward pass: \(a = xy = 0\), \(b = \sin x = 0\), \(f = a + b = 0\).

**Step 2.** Seed the output: \(\bar f = 1\).

**Step 3.** Reverse through the sum: \(\bar a = 1\) and \(\bar b = 1\).

**Step 4.** Reverse through the product: \(\bar x += \bar a \cdot y = 1\), \(\bar y += \bar a \cdot x = 0\).

**Step 5.** Reverse through the sine: \(\bar x += \bar b \cdot \cos x = 1\), so \(\bar x = 2\).

**Answer.** \(\partial f/\partial x = 2\), \(\partial f/\partial y = 0\).

**Check.** Analytically, \(\partial f/\partial x = y + \cos x = 1 + 1 = 2\), and \(\partial f/\partial y = x = 0\).

## Derivation

Reverse-mode automatic differentiation applies the chain rule to the computation graph from the output backward, accumulating adjoints \(\bar v = \partial f/\partial v\) at each node. The cost is one forward pass and one backward pass, independent of the number of inputs, which is why it is the standard for a scalar loss with many parameters. Forward mode instead propagates derivatives from the inputs, costing one pass per input, which is preferable when the input dimension is small. Both compute exact derivatives of the program, up to floating-point rounding, unlike symbolic differentiation which can blow up in expression size.

### Common mistake

Assuming the derivative is of the mathematical function rather than of the program. Control flow, branches and in-place operations make the program piecewise smooth, and autodiff differentiates the branch actually taken, which may differ from the derivative of the formula on paper.
