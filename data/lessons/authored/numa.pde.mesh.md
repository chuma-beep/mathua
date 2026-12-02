# Mesh refinement

Mesh refinement reduces the cell size where accuracy is needed. For a smooth solution the error falls at a rate set by the polynomial degree and the norm used.

## h and p

h-refinement subdivides cells and keeps the degree fixed. p-refinement raises the degree on fixed cells; both reduce error, with different sparsity consequences.

## Error rate

For piecewise linear elements in the energy norm the error is \(O(h)\). In the \(L^{2}\) norm it is \(O(h^{2})\).

## Adaptivity

An error estimator marks cells with the largest local error. Refining only those cells reaches a target accuracy with far fewer unknowns than uniform refinement.

To check your understanding, subdivide the cells, halve the cell size and estimate the local error.

Refinement is a choice between smaller cells, higher degree and better placement.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (mesh grading controls the error near layers)

For a solution with a boundary layer of width $\varepsilon$, a uniform mesh needs $h\ll\varepsilon$ and hence $O(1/\varepsilon)$ points, whereas a graded mesh with nodes $x_j=\varepsilon\,\frac{e^{\sigma j/n}-1}{e^{\sigma}-1}$ resolves the layer with $O(\log(1/\varepsilon))$ points.

## Proof

The interpolation error on an interval of length $h_j$ is $\frac{h_j^2}{8}\max|u''|$. In the layer $u''$ is of size $\varepsilon^{-2}$, so equioscillation requires $h_j\propto\varepsilon$ there, which a uniform mesh can only achieve with $1/\varepsilon$ points. Geometric grading makes $h_j$ grow proportionally to the distance from the boundary, so the product $h_j^2|u''|$ stays bounded and the total error is $O(n^{-2})$ independent of $\varepsilon$.

## Worked example

**Step 1.** Layer width $\varepsilon=10^{-3}$, domain $[0,1]$, target $h\le10^{-4}$ in the layer.
**Step 2.** A uniform mesh needs $10^4$ points; a graded mesh with ratio $\rho=1.2$ has first interval $(\rho-1)\rho^{-n}$, which is below $10^{-4}$ once $\rho^n>2000$, that is $n\ge42$.
**Step 3.** Both give the same local error at the wall, at a cost ratio of about 240.

**Answer.** about 42 graded points against $10^4$ uniform points.

**Check.** At the wall the first graded interval is $0.2\cdot1.2^{-42}=8.4\times10^{-5}$, just inside the target, while the last interval is $1.2^{41}$ times longer.

### Common mistake

grading toward the wrong boundary; the layer sits where the neglected highest derivative is needed, so the mesh must be fine there and coarse elsewhere.
