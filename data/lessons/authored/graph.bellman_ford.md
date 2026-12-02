# Bellman-Ford shortest paths

Bellman-Ford relaxes every edge repeatedly and tolerates negative edge weights. A further improvement after n minus 1 passes reveals a negative cycle.

## Relaxation

Start the source at distance 0 and every other vertex at infinity. For each edge, replace the distance to its head when the path through its tail is shorter. Repeat the full pass n minus 1 times.

## Negative cycles

If a distance still improves on pass n, the graph has a negative cycle reachable from the source. The cycle can be traversed repeatedly to make the path arbitrarily short. Bellman-Ford reports this instead of a finite distance.

## Path length

The predecessor pointer records the last edge used to improve a distance. Following the pointers from the target back to the source gives a shortest path. The number of pointers is the number of edges in that path.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Bellman-Ford and negative cycles)

Relaxing every edge $n-1$ times computes all single-source distances even with negative weights; a further pass that still relaxes some edge proves the existence of a negative cycle reachable from the source.

## Proof

A shortest walk without repeated vertices has at most $n-1$ edges, so after $k$ passes the algorithm has found all shortest paths using at most $k$ edges; induction on $k$ proves this. After $n-1$ passes all shortest paths are found, and a further relaxation means a shorter walk exists, which must repeat a vertex, and the repeated segment is a negative cycle.

## Worked example

**Step 1.** Edges $s-a$ 4, $s-b$ 5, $a-b$ $-3$, $b-t$ 3.
**Step 2.** Pass one: $a=4$, $b=1$, $t=4$. Pass two: no change.
**Step 3.** A negative cycle $b\to a\to b$ with total $-6$ would be detected by a third relaxation.

**Answer.** Distances $a=4$, $b=1$, $t=4$.

**Check.** The path $s-a-b-t$ costs $4-3+3=4$, cheaper than the direct $s-b-t$ at 8.

### Common mistake

running only one or two passes for a long chain; the number of passes needed is the number of edges in the longest shortest path.
