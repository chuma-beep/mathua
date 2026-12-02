# Compressed sparse row storage

Compressed sparse row storage keeps the nonzero values in row order and records where each row starts. It removes the zeros a dense array would store.

## Three arrays

The values array and the column-index array each hold one entry per nonzero. The row-pointer array holds one entry per row plus one.

## Row access

Row i occupies the half-open slice between pointers i and i+1. Reading a row is a contiguous scan of two parallel arrays.

## Cost

Storage is \(2\,\mathrm{nnz}+n+1\) numbers instead of \(mn\). The format wins whenever the matrix is sparse enough.

To check your understanding, name the three arrays, read the row pointers and count the stored numbers.

Compressed storage makes the zero structure explicit and the nonzeros contiguous.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (compressed sparse row stores the nonzeros row by row)

CSR uses three arrays: values in row-major order, column indices aligned with them, and a row pointer of length $n+1$ whose $i$-th entry is the index of the first nonzero of row $i$. Storage is $2\,\mathrm{nnz}+n+1$, and a matrix-vector product costs $O(\mathrm{nnz})$ flops.

## Proof

The row pointer is nondecreasing because the rows are stored consecutively, so the nonzeros of row $i$ are exactly the entries in positions $\text{ptr}[i]$ through $\text{ptr}[i+1]-1$. Multiplying by $x$ accumulates $y_i\mathrel{+}=v_jx_{c_j}$ over those positions, touching each stored entry once and each element of $x$ only through the column indices, so the work is proportional to the number of nonzeros.

## Worked example

**Step 1.** $A=\begin{pmatrix}4&-1&0\\-1&4&-1\\0&-1&4\end{pmatrix}$.
**Step 2.** values $=(4,-1,-1,4,-1,-1,4)$, columns $=(0,1,0,1,2,1,2)$, pointer $=(0,2,5,7)$.
**Step 3.** Storage is $7+7+4=18$ integers and reals against $9$ for the dense matrix.

**Answer.** 18 stored numbers for a $3\times3$ matrix with 7 nonzeros.

**Check.** Row 1 of the product: $4x_0-x_1$, obtained from positions 0 and 1, which is what the pointer entries $0$ and $2$ delimit.

### Common mistake

using CSR for repeated column access; CSC or a transpose is needed there, because scanning a column in CSR is linear in the number of nonzeros per row.
