# Minimum-cost flow

A minimum-cost flow sends a required amount from source to sink at the least total cost, with capacities and per-unit edge prices.

## The cost

For a flow \(f\) and edge costs \(c_e\), the total cost is \(\sum_e c_e f_e\). The problem minimises this sum subject to capacity constraints and conservation at every vertex except the source and sink.

## Residual costs

Sending flow along an edge creates a residual edge in the opposite direction with cost \(-c_e\). Negative residual costs signal that rerouting can lower the total, which is why successive shortest paths need reduced costs or potentials.

## Optimality

A feasible flow of the required value is optimal exactly when the residual network contains no negative-cost cycle. The cycle condition is the flow analogue of complementary slackness.

To check your understanding, multiply flow by unit cost, reverse an edge and build the residual network.

Capacity and conservation fix the feasible flows, and the cost function picks the cheapest one.

## Theorem (min-cost flow by successive shortest paths)

For a network with capacities and per-unit costs, a feasible flow of a given value with minimum cost exists, and the successive-shortest-path algorithm finds it: repeatedly augment along a shortest (by cost) path in the residual network. Optimality holds exactly when the residual network contains no negative-cost cycle.

## Proof

Each augmentation strictly decreases the cost among flows of the current value, and the residual shortest path maintains reduced costs nonnegative with respect to the potentials of the shortest-path computation. If a negative cycle exists, routing flow around it lowers cost without changing value, so optimality is impossible; conversely when no negative cycle remains, the flow satisfies the complementary slackness conditions of the linear program and is optimal.

## Worked example

**Step 1.** Two routes $s\to a\to t$ (cost 1+4) and $s\to b\to t$ (cost 2+2), each capacity 1, and demand 1.
**Step 2.** The shortest path costs 4 via $b$.
**Step 3.** For demand 2 the second unit takes the other route at cost 5, total 9.

**Answer.** Cost 4 for one unit and 9 for two.

**Check.** The residual network after the first augmentation has a reverse edge $t\to b$ of cost $-2$, and no cycle of negative total cost exists, so the flow is optimal.

### Common mistake

using the shortest path on the original graph instead of the residual network, which misses rerouting opportunities through reverse edges.
