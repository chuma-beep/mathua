# Konig's theorem

Konig's theorem equates the maximum matching and the minimum vertex cover in a bipartite graph.

## The equality

In a bipartite graph the size of a maximum matching equals the size of a minimum vertex cover. One inequality is immediate, since a cover must meet every edge of a matching, and the other comes from an augmenting-path argument.

## Duality

The theorem is the integral case of linear-programming duality for the matching polytope. The matching and cover problems are a primal-dual pair, and bipartiteness makes both optima integral.

## Small examples

A path on \(n\) vertices has a maximum matching of \(\lfloor n/2\rfloor\) and a minimum cover of the same size. A cycle on \(n\) vertices has matching \(\lfloor n/2\rfloor\) and cover \(\lfloor n/2\rfloor\). The complete bipartite graph \(K_{m,n}\) has both equal to \(\min(m,n)\).

To check your understanding, bound a cover below by a matching, write the matching LP and compute a path matching.

Matchings and vertex covers are dual in bipartite graphs, and their optimal values coincide.

## Theorem (Konig's theorem)

In a bipartite graph the maximum matching size equals the minimum vertex cover size, and this duality fails for general graphs, where $K_3$ has matching number 1 and cover number 2.

## Proof

Take a maximum matching and build the alternating tree from the unmatched vertices of one side; the vertices reachable by alternating paths form a set whose complement is a vertex cover of the same size as the matching. Since every cover meets every matching edge at most once, cover size is at least matching size, and the construction gives equality.

## Worked example

**Step 1.** $C_4$ with vertices $1,2$ on one side and $a,b$ on the other, all four edges present.
**Step 2.** Maximum matching size 2.
**Step 3.** The cover $\{1,a\}$ has size 2 and meets every edge.

**Answer.** Both numbers equal 2.

**Check.** For $K_3$ the maximum matching is one edge and any cover needs two vertices, so the equality genuinely uses bipartiteness.

### Common mistake

applying the equality to an odd cycle; the alternating-tree construction breaks because the odd cycle closes.
