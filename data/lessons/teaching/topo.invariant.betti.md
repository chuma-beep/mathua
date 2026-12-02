# Betti Numbers

**Betti number:** The $n$-th Betti number $b_n$ is the rank of the $n$-th homology group, the number of independent $n$-dimensional holes. $b_0$ counts connected components, $b_1$ counts independent loops, and $b_2$ counts enclosed voids.

## Counting independent holes

Rank counts generators, not raw cycles: a loop that bounds a disk contributes nothing to $b_1$ because it is a boundary. For a graph, $b_1 = E - V + 1$, the number of independent cycles. For a closed orientable surface of genus $g$, $b_1 = 2g$ and $b_2 = 1$.

## Worked: the torus and the sphere

1. A circle has $b_1 = 1$: one independent loop.
2. A torus has $b_0 = 1$, $b_1 = 2$ and $b_2 = 1$: two loops and one void.
3. A sphere has $b_0 = 1$, $b_1 = 0$ and $b_2 = 1$: no loops, one void.

## Betti numbers and Euler characteristic

The Euler characteristic is the alternating sum of the Betti numbers: $\chi = b_0 - b_1 + b_2 - \cdots$. For the torus, $1 - 2 + 1 = 0$; for the sphere, $1 - 0 + 1 = 2$. Betti numbers carry more information than $\chi$, because they separate the dimensions that the alternating sum mixes together.

## Theorem

**Theorem.** For a finite CW complex $X$, the Betti numbers $b_k = \mathrm{rank}\, H_k(X;\mathbb{Z})$ are finite, and the Euler characteristic satisfies

$$\chi(X) = \sum_k (-1)^k b_k = \sum_k (-1)^k c_k,$$

where $c_k$ is the number of $k$-cells.

## Proof

Finiteness is immediate from the cellular chain complex: each $C_k$ is free of rank $c_k$, so all homology groups are finitely generated. Over the rationals, tensor the chain complex with $\mathbb{Q}$; exactness of the tensor with a field preserves homology, and $\dim_{\mathbb Q} H_k(X;\mathbb Q) = b_k$ because $\mathbb{Z}$-homology tensored with $\mathbb{Q}$ is $\mathbb{Q}^{b_k}$ plus torsion, which vanishes.

For the Euler characteristic, use the rank-nullity additivity: in a finite chain complex of vector spaces $0 \to V_n \to \dots \to V_0 \to 0$, the alternating sum of dimensions of the $V_k$ equals the alternating sum of dimensions of the homology groups. Apply this to $C_k \otimes \mathbb{Q}$: the left side is $\sum (-1)^k c_k$ and the right side is $\sum (-1)^k b_k$.

## Worked example

Compute $b_k$ for $\mathbb{RP}^2$ with its cell decomposition $1 + 1 + 1$.

**Step 1.** $H_0 = \mathbb{Z}$, so $b_0 = 1$. $H_1 = \mathbb{Z}/2$, which is torsion, so $b_1 = 0$. $H_2 = 0$, so $b_2 = 0$.

**Step 2.** $\sum (-1)^k b_k = 1 - 0 + 0 = 1$.

**Step 3.** $\sum (-1)^k c_k = 1 - 1 + 1 = 1$.

**Answer.** The Betti numbers are $(1, 0, 0)$ and $\chi = 1$, and the two computations agree.

**Check.** Over $\mathbb{F}_2$ the Euler characteristic is $1 - 1 + 0 = 0$, so characteristic $p$ computations can differ; Betti numbers are defined over a field and the torsion information is carried by the torsion subgroup, not by $b_k$.

### Counterexample

Betti numbers do not see torsion, so they cannot distinguish spaces whose homology differs only in finite summands. Over $\mathbb{Q}$ the real projective plane has $H_0 = \mathbb{Q}$, $H_1 = 0$ because $H_1(\mathbb{RP}^2;\mathbb{Z}) = \mathbb{Z}/2$ is pure torsion, and $H_2 = 0$. So its Betti numbers are $(1, 0, 0)$, exactly those of a single point, and yet the two spaces are not homotopy equivalent: $\mathbb{RP}^2$ is not contractible, as its fundamental group is $\mathbb{Z}/2$. The rational Betti numbers therefore lose both the torsion and the fundamental group, and the full integral homology is needed to recover either.
