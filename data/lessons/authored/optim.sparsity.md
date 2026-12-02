# Sparsity in optimization

A sparse model has mostly zero coefficients. Storing only the nonzeros makes large problems tractable.

## Nonzeros

A sparse matrix stores its nonzero entries with their row and column indices. The count of nonzeros, not the row count times the column count, sets the cost.

## Storage

Coordinate storage keeps a triple per nonzero. Compressed storage keeps the values plus one index per column, which is smaller and faster to scan.

## Work

A sparse matrix-vector product touches each nonzero once. Its cost is proportional to the nonzero count, which is why a dense method becomes affordable on a sparse model.

To check your understanding, count nonzeros, size coordinate storage and cost a product.

Sparsity is the structure that makes a large problem look small.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compare storage for a \(3\times1000\) matrix with three nonzeros per row.

**Step 1. Dense storage.** Three thousand entries, eight bytes each, about \(24\) kB.

**Step 2. Sparse storage.** Nine values, nine column indices and three row pointers, about \(200\) bytes.

**Step 3. Compare the product cost.** A matrix-vector product costs \(3000\) multiplications densely and \(9\) sparsely.

**Answer.** The sparse form is over a hundred times smaller here and the product over three hundred times cheaper.

**Check.** A matrix that is fully dense has no gain: the indices cost more than the values saved, which is why sparsity is measured before it is exploited.

## Theorem

A sparse matrix-vector product costs \(O(\mathrm{nnz})\), the number of stored nonzeros. Any method whose only matrix access is a product therefore inherits that cost, which is why iterative methods combine naturally with sparse data and direct factorisations do not.

### Common mistake

Storing a sparse matrix in a dense array and hoping the compiler notices. Nothing skips the zeros unless the data structure does.
