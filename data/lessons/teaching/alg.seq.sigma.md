# Sigma Notation

**Sigma notation:** a compact way to write a sum, with an index that runs from a lower limit to an upper limit and a term that depends on the index.

## Reading the notation

The capital sigma stands for a sum. Below it sits the index and its starting value, above it the final value, and to the right the term to be added as the index runs through the integers in between. Expanding the notation is a matter of substituting each integer in turn and adding the results. The index is a dummy: it disappears from the final value, and renaming it changes nothing.

## Sums of simple terms

Two sums recur often enough to be worth memorising: the sum of the first n integers is n times n plus one over two, and the sum of a constant n times is just the constant times n. A sum of a linear term splits into a constant multiple of the first sum plus a constant multiple of the second, using the distributive law across the sum. This turns most textbook sums into a short arithmetic exercise.

## Changing the index

Reindexing shifts where the sum starts and adjusts the term so the total is unchanged, which is useful when a formula assumes the index starts at one. Pulling a constant factor out of the sigma and splitting a sum into two are the other two manipulations worth knowing. Each is justified by the commutativity of addition and leaves the value untouched.

## Theorem (properties of sigma notation)

$\sum_{k=1}^n(ca_k+db_k)=c\sum a_k+d\sum b_k$, $\sum_{k=1}^n1=n$, $\sum_{k=1}^nk=\dfrac{n(n+1)}2$ and $\sum_{k=1}^nk^2=\dfrac{n(n+1)(2n+1)}6$.

## Proof

The linearity is a finite sum of terms regrouped. The constant sum counts $n$ ones. The formula for $\sum k$ is the arithmetic series with $a=d=1$, giving $n(n+1)/2$. The squares formula follows by telescoping $(k+1)^3-k^3=3k^2+3k+1$ and summing over $k$.

## Worked example

Evaluate $\sum_{k=1}^{10}(2k-1)$.

**Step 1.** Linearity: $2\sum k-\sum1$.

**Step 2.** $2\cdot55-10$.

**Step 3.** $110-10=100$.

**Answer.** 100, which is $10^2$, the sum of the first ten odd numbers.

**Check.** The sum is $1+3+\cdots+19=100$, an arithmetic series with average 10 over 10 terms.

### Common mistake

Applying $\sum k=n(n+1)/2$ with $n$ equal to the last index plus one, or forgetting that $\sum 1$ contributes $n$, not 1.
