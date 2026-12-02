# The Erdos-Stone theorem

The Erdos-Stone theorem identifies the chromatic number as the only quantity that controls the asymptotic Turán density. Every forbidden graph with chromatic number \(r+1\) behaves like \(K_{r+1}\).

## The density

For a fixed graph \(H\) with chromatic number \(\chi(H)=r+1\), the extremal number satisfies \(\mathrm{ex}(n,H)=\left(1-\frac1r+O(1)\right)\frac{n^2}{2}\). Only the chromatic number of the forbidden graph enters.

## The Turán graph

The extremal example is the balanced complete \(r\)-partite graph. Its edge count is \(\left(1-\frac1r\right)n^2/2\) up to a lower-order correction from unequal part sizes.

## Bipartite exceptions

A bipartite forbidden graph has chromatic number two, so the theorem predicts density zero. Mantel and Kőnig give the exact order instead, which is why bipartite extremal problems need separate methods.

To check your understanding, read the chromatic number, choose the number of parts and recognise a bipartite forbidden graph.

Chromatic number sets the asymptotic density, and the balanced complete multipartite graph is the extremal construction.

## Theorem (the Erdos-Stone theorem)

For a fixed graph $H$ with chromatic number $\chi(H)=r+1$, the maximum number of edges in an $H$-free graph on $n$ vertices is $\left(1-\frac1r+o(1)\right)\frac{n^2}{2}$, so the extremal density is governed only by the chromatic number of the forbidden graph.

## Proof

The lower bound comes from the Turan graph $T_r(n)$, which is $H$-free because $H$ needs $r+1$ colours and cannot embed in an $r$-partite graph. The upper bound is proved by supersaturation: any graph with density above $1-1/r$ plus $o(1)$ contains many copies of $K_{r+1}$ by the removal lemma, and a sufficiently large complete multipartite blow-up of $K_{r+1}$ contains $H$ because $H$ is $(r+1)$-chromatic and hence a homomorphic image of a subgraph of a blow-up of $K_{r+1}$.

## Worked example

**Step 1.** $H=C_5$ has $\chi=3$, so $r=2$.
**Step 2.** The extremal density is $1-1/2=1/2$.
**Step 3.** A bipartite graph on $n$ vertices with $n^2/4$ edges is $C_5$-free, matching the density.

**Answer.** Edge density $1/2$ for $C_5$-free graphs, the same as for triangle-free graphs.

**Check.** The two graphs have the same chromatic number and therefore the same asymptotic extremal density, even though $C_5$ is not a subgraph of $K_3$.

### Common mistake

expecting the extremal number to detect the exact structure of $H$; asymptotically only $\chi(H)$ matters.
