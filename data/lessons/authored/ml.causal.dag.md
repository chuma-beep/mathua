# Directed acyclic graphs

A causal graph records which variables may influence which. It is a bookkeeping device for assumptions, not a claim that the data can prove the arrows.

## The structure

A **directed graph** \(G = (V, E)\) has a finite vertex set \(V\) and a set of directed edges \(E \subseteq V \times V\). We write \(X \to Y\) for an edge from \(X\) to \(Y\), call \(X\) a **parent** of \(Y\) and \(Y\) a **child** of \(X\). A graph is **simple** when it has no self-loop \(X \to X\) and no two distinct edges between the same ordered pair. Most causal results assume a simple graph, and the edge count below does too.

A graph is **acyclic** when no directed cycle \(X_1 \to X_2 \to \dots \to X_k \to X_1\) exists. A simple acyclic directed graph on \(n\) vertices has at most \(n(n-1)/2\) directed edges, because each unordered pair carries at most one arrow: choosing both directions on a pair creates a two-cycle. Dropping acyclicity allows both directions on every pair and raises the bound to \(n(n-1)\). Dropping simplicity breaks the bound further: a self-loop already adds an edge, and parallel edges add without limit.

**Example.** The graph with vertices \(C, T, Y\) and edges \(C \to T\), \(C \to Y\), \(T \to Y\) has \(n = 3\) and 3 edges, which is the bound \(3 \cdot 2 / 2 = 3\). It is simple and acyclic, and it is the smallest graph in which \(T\) and \(Y\) share a cause.

## Paths

A **path** is a sequence of distinct vertices \(V_0, V_1, \dots, V_k\) with an edge between each consecutive pair, in either direction. A **directed path** follows the arrows. A path from the treatment \(T\) to the outcome \(Y\) is a **backdoor path** when its first edge points into \(T\), that is when it begins \(T \leftarrow V_1\). Such a path carries association between \(T\) and \(Y\) that is not the effect of \(T\), so it has to be closed before the effect can be read.

The middle vertex of a length-two path has three possible shapes, and they behave differently:

- **Chain** \(A \to B \to C\). The association flows through \(B\). Conditioning on \(B\) blocks the path.
- **Fork** \(A \leftarrow B \to C\). The common cause \(B\) produces the association. Conditioning on \(B\) blocks the path.
- **Collider** \(A \to B \leftarrow C\). Here the two arrows meet head to head. The path is blocked when \(B\) is not conditioned on, and conditioning on \(B\), or on any descendant of \(B\), **opens** it, because the condition selects on a common effect and makes the two causes informative about each other.

That last rule is the one most often stated backwards. In the graph above, \(T \to K \leftarrow Y\) is blocked while \(K\) is left alone, and adjusting for \(K\) creates association between \(T\) and \(Y\) that was not there.

## d-separation

Let \(Z\) be a set of vertices. A path is **blocked by \(Z\)** when it contains a chain or fork whose middle vertex lies in \(Z\), or a collider neither of which nor any of whose descendants lies in \(Z\). Two sets \(A\) and \(B\) are **d-separated by \(Z\)** when every path between them is blocked by \(Z\).

The **backdoor criterion** for the effect of \(T\) on \(Y\): a set \(Z\) is valid when

1. \(Z\) blocks every backdoor path from \(T\) to \(Y\), and
2. \(Z\) contains no descendant of \(T\), because conditioning on a descendant of the treatment removes part of the effect being measured.

Under these conditions the adjusted distribution is causal,
\[
P(Y \mid do(T = t)) = \sum_{z} P(Y \mid T = t, Z = z) P(Z = z).
\]

**Example.** Take \(C \to T\), \(C \to Y\), \(T \to M \to Y\) and \(T \to K \leftarrow Y\), so \(C\) is a confounder, \(M\) a mediator and \(K\) a collider. The only backdoor path is \(T \leftarrow C \to Y\). The set \(\{C\}\) blocks it and contains no descendant of \(T\), so it is valid. The sets \(\{M\}\), \(\{K\}\) and \(\{C, M\}\) are invalid: \(M\) and \(K\) are descendants of \(T\), and conditioning on \(K\) opens the collider path in addition. The empty set is invalid because the backdoor path stays open, which is why the raw comparison of \(T\) and \(Y\) is biased in this graph.

Adjustment is a statement about the graph, not about the sample size. A large study that adjusts for a collider is more precisely wrong than a small one that does not.

## Theorem (a DAG encodes conditional independences)

A directed acyclic graph with a distribution satisfying the Markov property factorises as $p(x)=\prod_jp(x_j\mid\mathrm{pa}(x_j))$, and its d-separation criterion reads off conditional independences: $X$ and $Y$ are independent given $Z$ when every path between them is blocked by a collider not in $Z$ or by a non-collider in $Z$.

## Proof

The factorisation follows by ordering the variables topologically and applying the chain rule, dropping the conditioning on non-descendants because the Markov property says each variable is independent of its non-descendants given its parents. D-separation is then equivalent to the factorisation of the joint into terms that separate $X$ and $Y$ given $Z$, which is the content of the global Markov property.

## Worked example

**Step 1.** Graph $X\to Z\to Y$ with no other edges; condition on nothing.
**Step 2.** The path through $Z$ is unblocked, so $X$ and $Y$ are dependent.
**Step 3.** Conditioning on $Z$ blocks it, so $X\perp Y\mid Z$.

**Answer.** $X$ and $Y$ marginally dependent, conditionally independent given $Z$.

**Check.** The factorisation $p(x)p(z\mid x)p(y\mid z)$ shows that given $z$, the term for $y$ does not involve $x$, which is the conditional independence.

### Common mistake

conditioning on a collider and believing it removes confounding; conditioning on a common effect of $X$ and $Y$ creates dependence where there was none.
