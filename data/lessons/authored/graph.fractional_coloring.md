# Fractional coloring

Fractional colouring allows colours to be shared, and the resulting optimum lies between the clique number and the chromatic number.

## The relaxation

Assign a nonnegative weight to each independent set so that every vertex receives total weight at least one. The fractional chromatic number is the minimum total weight, written \(\chi_f(G)\).

## Bounds

Every graph satisfies \(\omega(G)\le\chi_f(G)\le\chi(G)\). For a vertex-transitive graph, \(\chi_f(G)=n/\alpha(G)\), the order divided by the independence number.

## Values

The complete graph \(K_n\) has \(\chi_f=n\). A bipartite graph with at least one edge has \(\chi_f=2\), and the cycle \(C_5\) has \(\chi_f=5/2\). The last value is fractional even though every chromatic number is an integer.

To check your understanding, weight the independent sets, compare with the clique number and compute a complete graph.

Sharing colours across independent sets gives a linear programme whose optimum can be fractional.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (fractional chromatic number)

A fractional colouring assigns nonnegative weights to the independent sets of $G$ so that every vertex lies in sets of total weight at least 1. The fractional chromatic number $\chi_f(G)$ is the minimum total weight, and $\chi_f(G)\ge|V(G)|/\alpha(G)$ with equality for vertex-transitive graphs.

## Proof

For each colour class of a proper $k$-colouring, put weight 1 on that independent set; every vertex then has total weight 1 and the total is $k$, so $\chi_f\le\chi$. For the lower bound, sum the vertex constraints over all vertices: the left side is at least $|V|$, while each independent set of size at most $\alpha$ contributes weight times its size, so the total weight is at least $|V|/\alpha$.

## Worked example

Compute $\chi_f(C_5)$.

**Step 1.** The five maximum independent sets are the pairs of nonadjacent vertices, each of size 2, and each edge of $C_5$ lies in exactly one of them.

**Step 2.** Give weight $1/2$ to each of the five sets: every vertex lies in exactly two of them, so its total weight is 1.

**Step 3.** Total weight is $5\cdot\frac12=5/2$, and the lower bound $5/\alpha=5/2$ matches.

**Answer.** $\chi_f(C_5)=5/2=\chi_c(C_5)$, both strictly below $\chi(C_5)=3$.

**Check.** Each vertex sits in two of the five pairs, so its coverage is $2\cdot\frac12=1$ exactly, and the sum of edge coverages is 5 for 5 edges.

### Common mistake

Confusing fractional colouring with allowing each vertex several colours; the weights live on independent sets, not on vertices.
