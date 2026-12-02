# LDPC codes

A low-density parity-check code has a sparse parity-check matrix. Sparsity makes iterative belief propagation cheap, and well-designed codes approach the Shannon limit.

## The parity-check matrix

Codewords are the vectors orthogonal to every row of a sparse matrix \(H\). Each row is a parity check on a small set of bits.

## Iterative decoding

Variable nodes and check nodes exchange messages along the edges of a bipartite graph. Each round improves the posterior estimates.

## The rate

For an \(m\times n\) check matrix of rank \(m\), the code rate is \((n-m)/n\). Sparsity keeps both memory and per-round work linear.

To check your understanding, check a codeword, send variable messages and subtract the rank.

LDPC codes trade algebraic structure for graph structure. Their performance comes from message passing on a sparse graph rather than from a closed-form decoder.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (belief propagation is exact on a tree)

For a linear code whose Tanner graph is a tree, the sum-product algorithm computes the exact posterior marginal of every bit given the channel observations.

## Proof

Induct on the size of the tree. A leaf check node with one unknown incident bit returns the parity constraint's own message, which is exact because the check condition determines that bit. For an internal node, its subtrees are independent given the separating bit, so the messages arriving from distinct branches are independent evidence; multiplying them by the likelihood and normalising gives the exact conditional distribution of the separating bit. Combining the local messages along the tree therefore assembles the exact global marginal.

## Worked example

Single parity check $x_1\oplus x_2\oplus x_3=0$ over $\mathbb F_2$, with $x_1=1$, $x_2=0$ observed without noise and $x_3$ erased.

**Step 1.** The check node sends to $x_3$ the message "the parity of the other bits", which is $1\oplus0=1$.

**Step 2.** The channel sends the erasure (no information) for $x_3$, so the product is the single deterministic value.

**Answer.** Belief propagation recovers $x_3=1$ exactly, and the codeword $(1,0,1)$ satisfies the check.

**Check.** Summing the bits mod 2 gives $1+0+1=0$, so the decoded word is a codeword and it is the unique one consistent with the two observations.

### Common mistake

Belief propagation is exact only when the graph is a tree; in a graph with short cycles the messages are correlated and the algorithm is heuristic, which is why LDPC codes are designed with large girth rather than run on arbitrary sparse matrices.
