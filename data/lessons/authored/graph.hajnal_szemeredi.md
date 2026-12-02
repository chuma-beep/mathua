# The Hajnal-Szemeredi theorem

The Hajnal-Szemeredi theorem guarantees an equitable colouring with one more colour than the maximum degree.

## Equitable colouring

An equitable \(k\)-colouring partitions the vertices into \(k\) independent classes whose sizes differ by at most one. The theorem says every graph with maximum degree \(\Delta\) has an equitable \((\Delta+1)\)-colouring.

## Class sizes

With \(n\) vertices and \(\Delta+1\) classes, the largest class has \(\lceil n/(\Delta+1)\rceil\) vertices and the smallest has \(\lfloor n/(\Delta+1)\rfloor\). The complete graph \(K_n\) forces exactly this spread.

## Sharpness

The complete graph \(K_{\Delta+1}\) needs \(\Delta+1\) colours, and a disjoint union of cliques of order \(\Delta+1\) shows that fewer colours cannot be equitable in general. The bound is tight.

To check your understanding, state the class-size condition, divide the order by the colours and build a tight example.

One colour beyond the maximum degree is always enough, and the class sizes can always be balanced.

## Theorem (the Hajnal-Szemeredi theorem)

If a graph on $n$ vertices has maximum degree at most $\Delta$ with $n$ divisible by $r\ge1$ and $\Delta\le(r-1)n/r$, then its vertices partition into $n/r$ disjoint independent sets each of size $r$, that is an equitable $r$-colouring.

## Proof

Induct on $n$. Choose a set $S$ of $r$ vertices whose removal keeps the maximum degree condition; such a set exists by counting, since the number of vertices of degree $\Delta$ is at most $r-1$ and a random $r$-set misses them with positive probability. Colour the remainder equitably by induction, then insert $S$ into distinct colour classes using an augmenting-chain argument modelled on list colouring, which is possible precisely because $\Delta\le(r-1)n/r$.

## Worked example

**Step 1.** $C_5$ has $\Delta=2$, $r=1$: the condition $\Delta\le0$ fails, so nothing is claimed.
**Step 2.** With $r=2$: need $\Delta\le n/2=2.5$, which holds.
**Step 3.** A proper 2-colouring needs bipartiteness and $C_5$ is not bipartite, so the parity condition on $n$ matters for the balanced split.

**Answer.** The theorem's hypotheses exclude $C_5$ with $r=2$ because the balanced classes would have sizes 3 and 2 and $n$ is odd.

**Check.** For $C_4$ with $r=2$: $\Delta=2\le n/2=2$, and the bipartition gives two independent sets of size 2.

### Common mistake

dropping the divisibility of $n$ by $r$; the equitable partition asks for equal class sizes, which is impossible otherwise.
