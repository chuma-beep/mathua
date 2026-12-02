# Ends of groups

The number of ends counts the unbounded components left after removing a large compact set. The line has two ends, the plane has one, and a tree has infinitely many.

## The line

The Cayley graph of \(\mathbb{Z}\) is a line. Removing a long interval leaves two unbounded rays, so the group has two ends.

## Higher dimensions

For \(n \ge 2\), the Cayley graph of \(\mathbb{Z}^n\) has one end. Removing a large ball leaves the outside connected, because there is room to walk around it.

## Free groups

A free group of rank at least two has infinitely many ends. Its Cayley graph is a tree whose complement of a ball has many unbounded branches.

To check your understanding, count the rays, read the end count and recognise the tree.

The number of ends separates the line from every higher-dimensional lattice.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (the number of ends of a finitely generated group is $0$, $1$, $2$ or infinite).** Let $G$ be finitely generated and let $e(G)$ be the number of ends of its Cayley graph, that is, the supremum over compact $K$ of the number of unbounded connected components of $X \setminus K$, which is independent of the finite generating set. Then $e(G) \in \{0, 1, 2, \infty\}$.

## Proof

First, $e(G)$ is independent of the generating set: a change of generators is a quasi-isometry of the Cayley graphs, and a quasi-isometry induces a bijection between the sets of ends, because the preimage of a component far from a compact set is again a component far from a compact set.

Now suppose $2 \le e(G) < \infty$. Take a compact $K$ with $X \setminus K$ having exactly $e \ge 2$ unbounded components $C_1, \dots, C_e$. Since $G$ acts cocompactly, enlarge $K$ if necessary so that it contains a fundamental domain for the action together with all edges leaving it, that is, so that $GK = X$ and every translate of $K$ meets $K$ in a controlled way. Pick $g \in G$ with $gK$ disjoint from $K$ and lying in one component, say $C_1$. Then translation by $g$ permutes the unbounded components of $X \setminus K$ and sends $C_1$ to a component meeting the complement of $K \cup gK$. If $e \ge 3$, then $X \setminus (K \cup gK)$ has at least $e - 1 \ge 2$ unbounded components inside $C_1$ alone, so $e(G) \ge 2(e-1) > e$, contradicting maximality of $e$. Hence $e \le 2$ whenever $e$ is finite, so a finite number of ends is $0$, $1$ or $2$.

## Worked example

Compute the ends of three groups.

**Step 1.** $G = \mathbb{Z}$ with the path Cayley graph. Remove $K = [-N, N]$; the complement has two unbounded components, $(-\infty, -N)$ and $(N, \infty)$.

**Step 2.** $G = \mathbb{Z}^2$ with the grid. Remove the box $K = [-N,N]^2$; the complement of a box in the plane is connected and unbounded, so there is one unbounded component.

**Step 3.** $G = F_2$ with the $4$-regular tree. Remove the ball of radius $N$; each of the $4 \cdot 3^{N}$ outward edges leads into its own unbounded subtree, and no two of them meet.

**Step 4.** A finite group has a bounded Cayley graph, so for $K$ the whole graph there are no unbounded components.

**Answer.** $e(\mathbb{Z}) = 2$, $e(\mathbb{Z}^2) = 1$, $e(F_2) = \infty$, and $e(G) = 0$ for finite $G$.

**Check.** The theorem allows all four values and forbids $3$; the computation for $\mathbb{Z}^2$ also agrees with the intuition that a plane has one end, and with $\mathbb{Z}^d$ having one end for every $d \ge 2$.

### Counterexample

The classification fails without finite generation. Let $G$ be the infinite direct sum $\bigoplus_{\mathbb{N}} \mathbb{Z}$ with the generating set of all standard basis vectors. Its Cayley graph is the free product of countably many copies of $\mathbb{Z}$ at a point, a "star of lines", and removing the origin leaves countably many unbounded components, so the group has infinitely many ends; but removing a larger compact set that swallows the first $N$ coordinate lines leaves the remaining infinitely many, and no finite compact set ever leaves exactly $3$ components, consistent with the theorem. The point of the example is the opposite one: the statement "$e \in \{0,1,2,\infty\}$" is a theorem about *finitely* generated groups, and the proof above uses cocompactness of the action in an essential way. For a general connected locally finite graph the number of ends can be any cardinal, including $3$: take three rays joined at a common vertex and add a fourth ray whose vertices are all glued to each other at distance two, breaking local finiteness.
