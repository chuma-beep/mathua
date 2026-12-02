# Graph Products

**Cartesian product:** The Cartesian product $G \square H$ has vertex set $V(G) \times V(H)$, with $(u,v)$ adjacent to $(u',v')$ when $u = u'$ and $vv'$ is an edge of $H$, or $v = v'$ and $uu'$ is an edge of $G$. Its edge count is $|E(G)|\,|V(H)| + |V(G)|\,|E(H)|$.

## Two graphs at once

A vertex of the product is a pair, one coordinate from each factor. An edge changes exactly one coordinate along an edge of that factor. The product therefore combines the two graphs while keeping the coordinates independent, and its edge count is the sum of the edges contributed by changing the first coordinate and by changing the second.

## Worked: the Cartesian edge count

1. Take $G = P_3$ with 3 vertices and 2 edges, and $H = P_3$ with the same.
2. Edges from changing the first coordinate: $|E(G)|\,|V(H)| = 2 \cdot 3 = 6$.
3. Edges from changing the second: $|V(G)|\,|E(H)| = 3 \cdot 2 = 6$.

The product has 12 edges and 9 vertices, which is the $3 \times 3$ grid graph.

## Grids and hypercubes

The product of two paths is a grid; the product of $n$ copies of $K_2$ is the $n$-dimensional hypercube $Q_n$, with $2^n$ vertices and $n2^{n-1}$ edges. Products are a standard way to build larger graphs with controlled structure, and their distances add: $d_{G \square H}((u,v),(u',v')) = d_G(u,u') + d_H(v,v')$.

## Theorem (the Cartesian product adds degrees and spectra)

For the Cartesian product $G\,\square\,H$ the vertex set is $V(G)\times V(H)$ and $(u,x)(v,y)$ is an edge when $u=v$ and $xy$ is an edge of $H$, or $x=y$ and $uv$ is an edge of $G$. Then $\deg(u,x)=\deg_G(u)+\deg_H(x)$ and the eigenvalues are all sums $\lambda_i(G)+\mu_j(H)$.

## Proof

Each vertex has $\deg_G(u)$ neighbours of the first kind and $\deg_H(x)$ of the second, and these sets are disjoint, giving the degree formula. The adjacency matrix is $A_G\otimes I+I\otimes A_H$, a Kronecker sum; if $A_Gp=\lambda p$ and $A_Hq=\mu q$ then the vector $p\otimes q$ is an eigenvector with eigenvalue $\lambda+\mu$, and the $mn$ such products form a basis, so these are all the eigenvalues.

## Worked example

**Step 1.** $C_4\,\square\,K_2$ is the cube $Q_3$: eight vertices, each of degree $2+1=3$.

**Step 2.** The edge count is $e(C_4)|V(K_2)|+|V(C_4)|e(K_2)=4\cdot2+4\cdot1=12$.

**Step 3.** The eigenvalues of $C_4$ are $2,0,0,-2$ and of $K_2$ are $1,-1$, so those of $Q_3$ are $3,1,1,-1,1,-1,-1,-3$.

**Answer.** $Q_3$ has 8 vertices, 12 edges, degree 3, spectrum $\{3,1,1,1,-1,-1,-1,-3\}$.

**Check.** The spectrum is symmetric about 0 and sums to 0, as it must for a bipartite regular graph; $12=3\cdot8/2$.

### Common mistake

using the tensor product degree rule $\deg_G\deg_H$, which belongs to the categorical product, not the Cartesian one.
