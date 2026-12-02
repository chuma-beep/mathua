# Dijkstra's algorithm

Dijkstra's algorithm grows a set of settled vertices, always settling the unsettled vertex with the smallest tentative distance. Non-negative edge weights are what make the greedy choice safe.

## Relaxation

Settling a vertex relaxes each outgoing edge: if the tentative distance plus the edge weight is smaller, the neighbour's distance is replaced.

## The priority queue

A min-heap returns the closest unsettled vertex in logarithmic time. With a binary heap the whole algorithm costs \(O((V+E)\log V)\).

## Why weights must be non-negative

A negative edge could make a later path shorter than a settled distance, which would break the greedy invariant that settled distances are final.

To check your understanding, settle the closest vertex, extract the minimum and find the failing edge.

Dijkstra is a greedy algorithm with a proof obligation: each settled distance is the true shortest distance because no non-negative edge can improve it later.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Dijkstra settles distances in non-decreasing order)

In a directed graph with non-negative edge weights and a fixed source $s$, the vertex removed from the priority queue with the smallest tentative distance has that distance equal to the true shortest-path distance from $s$.

## Proof

Let $u$ be the vertex with the smallest tentative distance $d(u)$ at some iteration, and suppose for contradiction that the true distance $\delta(u)$ satisfies $\delta(u)<d(u)$. Take a true shortest path from $s$ to $u$ and let $y$ be its first vertex not yet settled. Along the path, the predecessor of $y$ is settled, so relaxing that edge gave $d(y)\le\delta(y)$; because every remaining edge weight is non-negative, $\delta(y)\le\delta(u)<d(u)$. But $d(y)$ is a tentative distance still in the queue, contradicting the choice of $u$ as minimal. Hence $d(u)=\delta(u)$, and settling it is safe.

## Worked example

Vertices $s,a,b,c,d$ with edges $s\to a\,(2)$, $s\to b\,(5)$, $a\to b\,(1)$, $a\to c\,(6)$, $b\to c\,(2)$, $b\to d\,(7)$, $c\to d\,(1)$.

**Step 1.** Start $d(s)=0$, others $\infty$. Settle $s$; relax: $d(a)=2$, $d(b)=5$.

**Step 2.** Settle $a$ at 2; relax $a\to b$: $2+1=3<5$, so $d(b)=3$; $a\to c$ gives $d(c)=8$.

**Step 3.** Settle $b$ at 3; relax $b\to c$: $3+2=5<8$, so $d(c)=5$; $b\to d$ gives $d(d)=10$.

**Step 4.** Settle $c$ at 5; relax $c\to d$: $5+1=6<10$, so $d(d)=6$.

**Step 5.** Settle $d$ at 6.

**Answer.** Distances $0,2,3,5,6$ for $s,a,b,c,d$; the shortest path to $d$ is $s\to a\to b\to c\to d$ of weight $6$.

**Check.** Summing the path edges gives $2+1+2+1=6$, and no cheaper route exists: any path through $s\to b$ already costs 5 before reaching $d$.

### Common mistake

Running Dijkstra with a negative edge breaks the proof, because the inequality $\delta(y)\le\delta(u)$ fails when weights can be negative; use Bellman–Ford there. A second mistake is re-relaxing an already settled vertex, which is unnecessary in Dijkstra and hides the bookkeeping error that caused the extra work.
