# Sparse matrix-vector products

A sparse matrix-vector product touches each nonzero once and writes one output entry per row. Its cost is proportional to the number of nonzeros rather than to the square of the order.

## Work count

Each nonzero contributes one multiplication and one addition, so the product costs nnz multiply-add operations. The output has one entry per row.

## Memory traffic

The product is memory bound: reading the values, the column indices and the input vector dominates the arithmetic. Blocking rows improves reuse of the input.

## Parallelism

Rows are independent, so the product parallelises without synchronisation. Load balance suffers when row lengths vary widely.

To check your understanding, count the multiply-adds, identify the streams and split by rows.

The sparse product is a memory problem more than an arithmetic one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sparse matrix-vector products scale with the nonzeros)

For $A$ with $\mathrm{nnz}$ nonzeros, computing $Ax$ costs $2\,\mathrm{nnz}$ flops and touches only the nonzero entries; for a matrix arising from a 5-point stencil on an $N\times N$ grid, $\mathrm{nnz}\approx5N^2$ against $N^4$ for the dense product.

## Proof

Each nonzero contributes one multiplication and one addition to the output, and the entries of $x$ that are multiplied by zeros contribute nothing. Counting for the 5-point stencil: each interior grid point couples to itself and four neighbours, giving about $5N^2$ nonzeros for $N^2$ unknowns, while the dense product would touch $N^4$ entries.

## Worked example

**Step 1.** $N=100$, so $N^2=10^4$ unknowns.
**Step 2.** Sparse product: $5\times10^4$ nonzeros, about $10^5$ flops.
**Step 3.** Dense product: $10^8$ flops, a ratio of 1000.

**Answer.** $10^5$ flops against $10^8$, a factor of 1000.

**Check.** Doubling $N$ doubles the sparse work per unknown but multiplies the dense work by four, so the advantage grows with resolution.

### Common mistake

using a sparse format for a dense matrix; the index arrays then cost more than the values and the product is slower than BLAS.
