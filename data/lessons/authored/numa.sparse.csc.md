# Compressed sparse column storage

Compressed sparse column storage mirrors the row format with the roles exchanged. It makes column access contiguous, which suits the column-oriented kernels of sparse factorisation.

## Layout

Values and row indices are grouped by column, and a pointer array of length n+1 marks where each column begins.

## Choosing a format

The row format suits row-wise products and triangular solves; the column format suits column updates and factorisation. Converting costs one pass over the nonzeros.

## Storage

The count is again \(2\,\mathrm{nnz}+n+1\), so the formats differ in access pattern rather than in size.

To check your understanding, group values by column, match format to kernel and count the stored numbers.

The two compressed formats hold the same numbers in a different order.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (compressed sparse column suits triangular solves and column access)

CSC is CSR of $A^{\mathsf T}$: values grouped by column, row indices, and a column pointer. It stores the same $2\,\mathrm{nnz}+n+1$ numbers, and it is the natural form for a sparse triangular solve, which walks the columns in order.

## Proof

The same argument as for CSR applies with rows and columns exchanged: the column pointer delimits each column's entries. A forward substitution $Ly=b$ computes $y_j=(b_j-\sum_{i<j}L_{ji}y_i)/L_{jj}$, which needs column $j$ of $L$ at step $j$; with CSC that column is contiguous, so the solve visits each nonzero once and costs $O(\mathrm{nnz})$.

## Worked example

**Step 1.** The same $A$ in CSC: values $=(4,-1,-1,4,-1,-1,4)$, rows $=(0,1,0,1,2,1,2)$, pointer $=(0,2,5,7)$.
**Step 2.** Column 1 occupies positions 2 to 4, holding $(-1,4,-1)$ with row indices $(0,1,2)$.
**Step 3.** A forward solve taking column 1 at step 1 reads three contiguous entries.

**Answer.** the same 18 numbers, with columns contiguous instead of rows.

**Check.** The pointer is again nondecreasing and ends at nnz, which is the invariant that makes the traversal safe.

### Common mistake

assuming CSR and CSC store different numbers; they hold the same nonzeros, and only the grouping differs, so conversion costs one pass.
