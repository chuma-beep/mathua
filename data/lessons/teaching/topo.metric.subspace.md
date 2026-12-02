# The Subspace Topology

**Subspace topology:** For a subset $A$ of a space $X$, the open sets of $A$ are exactly the traces $A \cap U$ with $U$ open in $X$. This is the coarsest topology that makes the inclusion of $A$ into $X$ continuous.

## Restricting the opens

The subspace topology keeps the ambient opens but cuts them down to $A$. A set can be open in $A$ without being open in $X$, because the points outside $A$ are no longer available to witness the openness. The definition also makes the inclusion map continuous by construction.

## Worked: an open set inside [0,1]

1. Take $A = [0,1]$ as a subspace of $\mathbb{R}$.
2. The set $[0, 1/2)$ is the trace of $(-1, 1/2)$, which is open in $\mathbb{R}$.
3. So $[0, 1/2)$ is open in the subspace, while it is not open in $\mathbb{R}$: no ball around 0 stays inside it.

## Which properties are inherited

Hausdorffness and metrizability pass to subspaces: separating ambient opens can be intersected with $A$. Compactness and connectedness do not always pass, because the subspace may omit the points that made the ambient space behave. Openness and closedness are relative: a subspace can have sets that are both, or neither, even when the ambient space is connected.

## Theorem

**Theorem.** Let $(X,d)$ be a metric space and $Y \subseteq X$. The subspace topology on $Y$ is exactly the topology induced by the restricted metric $d|_{Y\times Y}$. Consequently $U \subseteq Y$ is open in $Y$ iff $U = V \cap Y$ for some open $V \subseteq X$.

## Proof

Write $B_Y(y,r)$ for the ball computed in $Y$ and $B_X(y,r)$ for the ball in $X$. Since the metric is the same,
$$ B_Y(y,r) = \{z \in Y : d(y,z)<r\} = B_X(y,r)\cap Y. $$
So the metric topology of $Y$ has a basis of sets open in the subspace topology, and every subspace-open set is a union of such intersections. Conversely, a basis element $B_X(y,r)\cap Y$ of the subspace topology is a ball of $Y$, so the two topologies have the same basis. $\square$

## Worked example

Describe the subspace topology on $\mathbb{Z} \subseteq \mathbb{R}$.

**Step 1.** For $n \in \mathbb{Z}$, the ball $B(n,1/2)$ in $\mathbb{R}$ is $(n-1/2,\,n+1/2)$.

**Step 2.** Intersecting with $\mathbb{Z}$ gives $\{n\}$.

**Step 3.** Every singleton is therefore open in $\mathbb{Z}$, so every subset is open.

**Answer.** $\mathbb{Z}$ is discrete as a subspace of $\mathbb{R}$.

**Check.** Balls of radius $1/2$ around each integer are disjoint, which is exactly the discreteness witness; any radius below $1/2$ works.

### Counterexample

Completeness and compactness are not inherited by subspaces. $(0,1)$ is an open subspace of the complete space $\mathbb{R}$ and is not complete, since $1/n$ has no limit in it; it is also bounded but not compact, since the cover by $(1/n,1)$ has no finite subcover. Subspace topology preserves openness and closedness relative to $Y$, not metric completeness.
