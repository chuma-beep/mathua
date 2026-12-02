# Disjoint-set union

A disjoint-set structure maintains a partition of vertices under union operations. Union by size keeps the trees shallow and find returns a representative.

## Union by size

Each set starts as a singleton with size 1. A union attaches the smaller root under the larger root. The size of the new root is the sum of the two sizes. This keeps the depth logarithmic.

## Roots

The representative of a set is the root of its tree. Path compression points every visited vertex directly at the root. Two vertices are in the same set exactly when their roots are equal.

## Component size

The size stored at a root is the number of vertices in its component. After all unions, the root of a target vertex gives the component that contains it. The stored size is the answer.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (union-find with path compression)

Disjoint-set union with union by rank and path compression supports $n$ operations in $O(n\\,\\alpha(n))$ amortised time, where $\\alpha$ is the inverse Ackermann function, effectively constant.

## Proof

Union by rank keeps every tree of height at most $\\log n$, so a find costs $O(\\log n)$ even without compression. Path compression makes each traversed node point directly at the root; a charging argument assigns each node's cost to the rank increases along its path, and the rank can increase only logarithmically often, giving the inverse-Ackermann bound.

## Worked example

**Step 1.** Union 1-2, 3-4, then 1-3.
**Step 2.** Ranks: roots 2 and 4 each of rank 1, joined under one root, say 2.
**Step 3.** A find on 4 traverses 4 to 2 and then compresses 4 directly to 2.

**Answer.** Two sets become one after three unions, and the tree height stays at most 2.

**Check.** After the final union the parent of 4 becomes 2, so a second find on 4 takes one step instead of two.

### Common mistake

linking without rank, which can create a chain of length $n$ and degrade finds to linear time.
