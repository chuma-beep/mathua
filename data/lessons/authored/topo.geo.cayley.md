# Cayley graphs

The Cayley graph of a finitely generated group records multiplication by each generator. Its geometry reflects the algebra, and its degree is twice the number of generators for a free generating set.

## Degree

For the group \(\mathbb{Z}^n\) with its standard generators, the Cayley graph is the \(n\)-dimensional grid. Each vertex has \(2n\) neighbours, so the degree is \(2n\).

## Free groups

The free group \(F_k\) has a Cayley graph that is a \(2k\)-regular tree. The degree is twice the rank, and the graph is a tree because the group has no relations.

## Generators

The rank of a free abelian group equals the number of standard generators. A Cayley graph of \(\mathbb{Z}^n\) therefore has \(n\) generator directions and \(2n\) edges at each vertex.

To check your understanding, double the dimension, double the rank and count the directions.

The Cayley graph is the group's multiplication table drawn as a metric space.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Cayley graphs are well defined and equivariant).** Let $G$ be a group and $S$ a generating set. The graph with vertex set $G$ and an edge $\{g, gs\}$ for every $g \in G$ and $s \in S$ is connected, and left multiplication by any $h \in G$ is a graph automorphism. The action of $G$ on its Cayley graph is free and transitive on vertices.

## Proof

Write $C(G,S)$ for that graph. Connectivity: an element $g = s_1^{\epsilon_1}\cdots s_k^{\epsilon_k}$ with $s_i \in S$ and $\epsilon_i \in \{\pm 1\}$ is joined to the identity by the walk $e, s_1^{\epsilon_1}, s_1^{\epsilon_1}s_2^{\epsilon_2}, \dots, g$, because each step multiplies on the right by a generator or its inverse, and an edge $\{g, gs\}$ exists for every $s \in S$; if $s^{-1}$ is not itself in $S$ we still have the edge $\{gs, g\}$ from the vertex $gs$ with generator $s$, so traversing it backwards is legal. Since $S$ generates $G$, every vertex is reached.

Equivariance: left multiplication $L_h(g) = hg$ is a bijection of $G$. It sends the edge $\{g, gs\}$ to $\{hg, hgs\}$, which is again an edge at the vertex $hg$ with the same generator, so $L_h$ is a graph homomorphism, and $L_{h^{-1}}$ is its inverse.

Freeness: if $L_h$ fixes a vertex $g$, then $hg = g$, so $h = e$. Transitivity: $L_{hg^{-1}}(g) = h$.

## Worked example

Take $G = \mathbb{Z}^2$ and $S = \{(1,0), (0,1)\}$.

**Step 1.** Put vertices at every lattice point $(m,n) \in \mathbb{Z}^2$.

**Step 2.** For $s = (1,0)$ the edges are $\{(m,n), (m+1,n)\}$, the horizontal unit segments. For $s = (0,1)$ they are $\{(m,n), (m,n+1)\}$, the vertical unit segments.

**Step 3.** The result is the square grid, in which every vertex has exactly four neighbours: $(m \pm 1, n)$ and $(m, n \pm 1)$.

**Step 4.** Two vertices $(m,n)$ and $(p,q)$ are joined by a path of length $|m-p| + |q-p|$ and by no shorter path, since each edge changes exactly one coordinate by $1$.

**Answer.** $C(\mathbb{Z}^2, \{(1,0),(0,1)\})$ is the square grid, and the graph distance from $(0,0)$ to $(m,n)$ is the taxicab distance $|m| + |n|$.

**Check.** Translation by $(1,1)$ maps the grid to itself and sends $(0,0)$ to $(1,1)$, which matches the theorem: the regular action is by graph automorphisms, and no non-identity translation fixes a vertex.

### Counterexample

The Cayley graph depends on the generating set, not just on the group. For $G = \mathbb{Z}$ with $S = \{1\}$ the graph is a bi-infinite path: every vertex has degree $2$ and there are no cycles. For the same group with $S = \{2,3\}$ every vertex is joined to $n \pm 2$ and $n \pm 3$, so every vertex has degree $4$ and there is a cycle $0 \to 2 \to 5 \to 3 \to 0$, whose step differences are $+2, +3, -2, -3$. So "the" Cayley graph is defined only once a generating set is fixed, and degree and girth are generating-set artefacts while, by the growth theorem, the growth type is not.
