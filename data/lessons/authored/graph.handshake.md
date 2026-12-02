# The handshake lemma

The handshake lemma counts each edge twice when the degrees are summed. It is the first constraint every degree sequence must satisfy.

## Summing the degrees

For a graph with \(m\) edges and degrees \(d_1,\dots,d_n\), \(\sum_i d_i = 2m\). Each edge contributes one to the degree of each endpoint, so the total is even.

## Counting odd vertices

The number of vertices of odd degree is even, because the sum of the even degrees is even and the total is even. A degree sequence with an odd number of odd entries cannot be drawn.

## Average degree

The average degree is \(2m/n\). A graph with average degree \(d\) therefore has \(dn/2\) edges, and a graph with minimum degree \(\delta\) has at least \(\delta n/2\) edges.

To check your understanding, double the edge count, count odd degrees and divide the degree sum by the order.

Every edge is counted at both ends, and that single observation constrains every degree list.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the handshake identity)

In any graph, $\sum_{v}\deg(v)=2m$, where $m$ is the number of edges; consequently the number of vertices of odd degree is even.

## Proof

Count the pairs $(v,e)$ where $v$ is an endpoint of $e$. Summing over vertices gives $\sum_v\deg(v)$ because each vertex is counted once per incident edge. Summing over edges gives $2m$ because each edge has exactly two endpoints. The two counts agree. Modulo 2 the identity reads $\sum_v\deg(v)\equiv0$, so the number of odd terms is even.

## Worked example

**Step 1.** The degree sequence $3,2,2,1$ has sum 8, so any graph realising it has $m=4$ edges.

**Step 2.** Two degrees are odd, so the count of odd-degree vertices is even.

**Step 3.** $K_4$ has degrees $3,3,3,3$, sum 12, hence $m=6$.

**Answer.** $m=4$ for the first sequence and $m=6$ for $K_4$.

**Check.** $8/2=4$ and $12/2=6$, and both degree sequences have an even number of odd entries.

### Common mistake

concluding that every degree sequence with even sum is graphical: $3,3,1,1$ has even sum 8 but no simple graph realises it.
