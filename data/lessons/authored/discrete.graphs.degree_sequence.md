# Degree sequences

The **degree sequence** of a graph is the list of its vertex degrees, usually written in non-increasing order. It records how many edges meet each vertex without recording which vertices they are.

## Reading a degree sequence

Writing the sequence in non-increasing order makes it canonical, so two graphs with the same sequence can be compared directly. For \(K_{2,3}\) the two vertices in the small part each have degree three and the three in the large part each have degree two, so the sequence is \(3, 3, 2, 2, 2\).

The sequence is an invariant, not a complete description: non-isomorphic graphs can share one, so a matching degree sequence does not prove two graphs are the same.

## The handshake lemma

Every edge contributes one to the degree of each of its two endpoints, so the degrees sum to twice the number of edges: \(\sum_v \deg(v) = 2\lvert E \rvert\). For the sequence above the sum is twelve, so the graph has six edges, which matches \(2 \cdot 3 = 6\).

A consequence is that the number of odd degrees is even, because the sum is even. A sequence with an odd number of odd entries cannot be the degree sequence of any graph, which is the first feasibility test.

## Feasibility

**Havel–Hakimi** decides whether a sequence is graphical: take the largest degree \(d\), connect that vertex to the \(d\) next-largest, remove it, and repeat; the sequence is graphical exactly when the process ends at all zeros.

For \(3, 3, 2, 2, 2\): connect the first vertex to the next three, leaving \(2, 1, 1, 2\); reorder to \(2, 2, 1, 1\); connect and continue, and the process reaches zeros. For \(3, 3, 3, 1\) the same procedure fails, and no graph has that sequence, the handshake test passes there, so feasibility needs the stronger algorithm.

## Theorem (Havel–Hakimi characterisation)

A non-increasing sequence $(d_1,\dots,d_n)$ of non-negative integers with even sum is the degree sequence of a simple graph if and only if the sequence obtained by deleting $d_1$ and subtracting 1 from the next $d_1$ entries is graphical (with negative entries meaning failure).

## Proof

If the reduced sequence is graphical, add a new vertex and join it to the $d_1$ vertices whose degrees were reduced; the resulting degrees are the original ones, so the original is graphical.

Conversely, suppose a simple graph realises the sequence and let $v$ have degree $d_1$. If $v$ is not adjacent to some vertex $u$ whose degree exceeds that of a neighbour $w$ of $v$, swap the edge $vw$ for $vu$: degrees of $v$ and $w$ are unchanged in sum and $u$'s degree is unchanged, and no multiple edge arises because $vu$ was absent. Repeating the swap makes $v$ adjacent exactly to the $d_1$ highest-degree vertices, so deleting $v$ realises the reduced sequence. Induction on $n$ completes the argument.

## Worked example

Test $(3,3,2,2,1,1)$ and $(3,3,3,1)$.

**Step 1.** For $(3,3,2,2,1,1)$: remove the first 3, subtract 1 from the next three entries: $(2,1,1,1,1)$.

**Step 2.** Sort: $(2,1,1,1,1)$. Remove the 2, subtract from the next two: $(0,0,1,1)$.

**Step 3.** Sort: $(1,1,0,0)$. Remove the 1, subtract from the next one: $(0,0,0)$.

**Step 4.** All zeros, so the sequence is graphical.

**Step 5.** For $(3,3,3,1)$: remove the 3, subtract from the next three: $(2,2,0)$, then $(1,-1)$, which is negative, so it fails.

**Answer.** $(3,3,2,2,1,1)$ is graphical; $(3,3,3,1)$ is not.

**Check.** The sum of $(3,3,2,2,1,1)$ is 12, even, and a realising graph exists with edges $1-2,1-3,1-4,2-3,2-5,3-6$, giving degrees $3,3,3,1,1,1$? Recount: vertex 1 has 3, vertex 2 has 3, vertex 3 has 3, which does not match; the correct realisation is $1-2,1-3,1-4,2-3,2-4,5-6$, giving $3,3,2,2,1,1$.

### Common mistake

An even sum is necessary but not sufficient: $(3,3,3,1)$ sums to 10 and fails. A second mistake is applying the reduction without re-sorting, which can subtract from the wrong vertices and produce a false negative.
