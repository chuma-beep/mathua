# Multiple kernel learning

Multiple kernel learning combines several kernels into one. The combination weights are learned with the classifier instead of being fixed in advance.

## The combination

The combined kernel is a non-negative weighted sum of base kernels. The weights are usually constrained to sum to one.

## The cost

Each base kernel supplies an \(n \times n\) Gram matrix. With \(k\) kernels the storage is \(k n^2\) entries before optimisation.

## The purpose

Different kernels see different similarity notions. Learning the weights selects the useful notions for the task.

To check your understanding, weight the sum, count the Gram matrices and compare kernel views.

Multiple kernel learning chooses the similarity rather than assuming it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sums and products of kernels are kernels)

If $k_1,k_2$ are positive semidefinite then $k_1+k_2$ and $k_1k_2$ are positive semidefinite; more generally any polynomial with nonnegative coefficients in PSD kernels is a kernel.

## Proof

For the sum, $c^{\mathsf T}(K_1+K_2)c=c^{\mathsf T}K_1c+c^{\mathsf T}K_2c\ge0$. For the product, use the feature maps: $k_1(x,y)k_2(x,y)=\langle\phi_1(x),\phi_1(y)\rangle\langle\phi_2(x),\phi_2(y)\rangle=\langle\phi_1(x)\otimes\phi_2(x),\phi_1(y)\otimes\phi_2(y)\rangle$, an inner product in the tensor product space. Nonnegative combinations follow from the cone structure.

## Worked example

**Step 1.** $k_1$ linear, $k_2$ RBF with $\gamma=1$; at $x=0$, $y=1$.
**Step 2.** $k_1=0$ and $k_2=0.3679$.
**Step 3.** The sum is $0.3679$ and the product is $0$.

**Answer.** sum $0.3679$, product $0$.

**Check.** Both remain PSD: the sum's Gram matrix is the sum of two PSD matrices, and the product's is the Hadamard product of two PSD matrices, which is PSD by the Schur product theorem.

### Common mistake

subtracting a kernel to sharpen it without checking definiteness; the difference of two PSD kernels need not be PSD.
