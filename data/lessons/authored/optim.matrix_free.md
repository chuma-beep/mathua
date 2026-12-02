# Matrix-free methods

A matrix-free method never forms the matrix. It asks for products with vectors and builds the solution from those products.

## Products only

Conjugate gradients need one product per iteration and a few vector updates. The matrix can therefore be a function that computes the product on demand.

## Iterations

The method converges in at most the dimension of the problem in exact arithmetic. In practice the iteration count depends on the condition number.

## Memory

Only a handful of vectors are stored. A factorisation would store a matrix that may not fit, so the memory saving is the point.

To check your understanding, count products, bound exact iterations and count vectors.

Matrix-free methods replace storage with repeated multiplication.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare forming and not forming a \(10^4\times10^4\) matrix.

**Step 1. Dense storage.** \(10^8\) entries, about \(800\) MB.

**Step 2. Matrix-free product.** A fast transform computes the product in about \(10^4\log_2 10^4\approx1.3\cdot10^5\) operations using \(O(10^4)\) memory.

**Step 3. Iterations.** A hundred products cost \(1.3\cdot10^7\) operations and never materialise the matrix.

**Answer.** The matrix-free route is both smaller and faster than a single dense formation.

**Check.** For a matrix with no structure the product costs the same as storage, and the only gain is memory.

## Theorem

A Krylov method needs only products with vectors, so an operator supplied as a function is enough. Conjugate gradients, GMRES and Lanczos all fit this form, and the convergence rate depends on the spectrum rather than on the entries.

### Common mistake

Assuming matrix-free means cheap. If the operator hides an expensive simulation, each product is expensive and the iteration count is unchanged.
