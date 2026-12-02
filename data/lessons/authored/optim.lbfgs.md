# Limited-memory quasi-Newton

A quasi-Newton method stores an approximate inverse Hessian, which is a full matrix. Limited memory keeps only the last few update pairs and applies them as a two-loop recursion.

## The storage

Each iteration stores the step and the gradient change, two vectors of the problem dimension. With a memory of ten pairs the cost is twenty vectors regardless of the dimension.

## The two-loop recursion

The product of the approximate inverse with a vector is computed by walking the pairs backward and then forward. The result equals the product of the implied dense matrix without forming it.

## The scaling

A scalar scaling of the initial matrix is chosen from the latest pair so that the implied step has a sensible length. That choice is what makes the method competitive with a well-tuned gradient method on poorly scaled problems.

To check your understanding, keep recent step pairs, walk pairs backward and use the latest pair.

Limited-memory quasi-Newton keeps the curvature information that fits in a fixed budget and discards the rest.

## Worked example

Run two iterations of L-BFGS with memory \(m = 2\) on \(f(x) = \tfrac12 x^2\) from \(x_0 = 4\), after two steps that produced displacements \(s_1 = -3\) and \(s_2 = -1\) with gradient differences \(y_1 = 3\) and \(y_2 = 1\).

**Step 1.** The two-loop recursion starts from the last pair \((s_2, y_2)\): the scaling is \(\gamma = s_2^\top y_2 / y_2^\top y_2 = (1\cdot1)/(1\cdot1) = 1\).

**Step 2.** Backward pass over the stored pairs accumulates the scalars \(\alpha_i = s_i^\top q / y_i^\top s_i\): here \(s_1^\top q = -3q\) and \(y_1^\top s_1 = 3(-3) = -9\), so \(\alpha_1 = q/3\).

**Step 3.** Forward pass corrects the direction with the same pairs, producing a direction close to \(-x\), which is the Newton direction for this quadratic.

**Answer.** The quasi-Newton direction is \(p \approx -x\), and the step reaches the minimum in one move for an exact line search.

**Check.** For a quadratic the secant pairs recover the curvature exactly, so the two-loop recursion reproduces the inverse Hessian \(1\) and the step is \(x - x = 0\).

## Derivation

L-BFGS keeps the last \(m\) displacement-gradient pairs and applies the two-loop recursion to compute \(H_k g_k\) without forming \(H_k\). The pairs satisfy the secant equation \(B_{k} s_k = y_k\), and the recursion is the compact representation of the inverse update. The initial scaling \(\gamma = s^\top y / y^\top y\) makes the first direction well scaled, and the memory \(m\) trades accuracy for storage, with \(m\) between \(5\) and \(20\) typical.

### Common mistake

Storing the full inverse Hessian approximation while claiming limited memory. The point of L-BFGS is that only the \(m\) pairs are kept; materialising a dense matrix restores the \(O(n^2)\) cost the method exists to avoid.
