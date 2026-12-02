# Nets and convergence

A net is a generalised sequence indexed by a directed set. It converges when it is eventually inside every neighbourhood of a point.

## Directed sets

A directed set is a partially ordered set in which every two elements have an upper bound. The finite subsets of a finite set ordered by inclusion form a directed set. A net assigns a value to every element of the directed set.

## Convergence

A net converges to a point when every neighbourhood of the point contains all values beyond some index. An eventually constant net converges to its eventual value. A net that alternates between two values has two cluster points.

## Cluster points

A cluster point is a point that every neighbourhood meets arbitrarily far out in the net. Even and odd subsequences can converge to different cluster points. The set of cluster points describes the possible limits of subnets.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

## Theorem

**Theorem.** A topological space $X$ is compact if and only if every net in $X$ has a convergent subnet.

## Proof

Suppose $X$ is compact and $(x_\alpha)_{\alpha \in A}$ is a net. If no subnet converged, every $x \in X$ would have a neighbourhood $U_x$ and an index $\alpha_x$ with $x_\beta \notin U_x$ for all $\beta \ge \alpha_x$. Compactness extracts a finite subcover $U_{x_1}, \dots, U_{x_n}$; taking $\alpha$ above all $\alpha_{x_i}$ gives $x_\alpha \in U_{x_i}$ for some $i$, contradicting $x_\alpha \notin U_{x_i}$ for $\alpha \ge \alpha_{x_i}$.

Conversely, if $X$ is not compact there is a cover $\{U_i\}$ with no finite subcover. Order finite subsets $F$ of the index set by inclusion and choose $x_F \notin \bigcup_{i \in F} U_i$. Any subnet converging to $x$ would eventually lie in the cover element $U_j$ containing $x$, but for $F \ni j$ the point $x_F$ lies outside $U_j$; the subnet cannot converge.

## Worked example

Take $X=[0,1]$ and the net indexed by $n \in \mathbb{N}$ with $x_n = (-1)^n$.

**Step 1.** The even-indexed subnet is constantly $1$, so it converges to $1 \in X$.

**Step 2.** The odd-indexed subnet is constantly $-1$, outside $X$; only the even one is a subnet inside $X$ and it converges.

**Answer.** The net has a convergent subnet, as compactness requires.

**Check.** The open cover $\{[0, 0.6), (0.4, 1]\}$ of $[0,1]$ has a two-element subcover, matching the finite-subcover side of the theorem.

### Counterexample

In $X=(0,1]$ the net $x_n = 1/n$ converges in $\mathbb{R}$ to $0$, and $0 \notin X$. No subnet can converge inside $X$, because a subnet is eventually within any neighbourhood of any $x \in X$ and $|1/n - x| \ge x/2$ for large $n$. So a bounded net in a non-compact space can fail to have a convergent subnet; the hypothesis is compactness, not boundedness.
