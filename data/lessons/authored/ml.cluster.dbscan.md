# DBSCAN

DBSCAN studies DBSCAN forms clusters from dense neighbourhoods and labels the rest as noise. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Core points

Core points starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Clusters

Clusters carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Noise

Noise interprets the result and checks it against the definition. Compare with a second example and state what the answer means in dbscan.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (DBSCAN finds dense regions and labels the rest as noise)

With radius $\varepsilon$ and minimum points $m$, a point is core if its $\varepsilon$-neighbourhood contains at least $m$ points, border if it is within $\varepsilon$ of a core point but not core, and noise otherwise; clusters are the connected components of the core points under the $\varepsilon$-relation.

## Proof

The definition partitions the points by local density, so a cluster can be any shape as long as it is connected through dense regions. Its correctness follows from the fact that density-connectivity is an equivalence relation on the core points, whose classes are the clusters, and border points attach to exactly one cluster because two core points within $\varepsilon$ of the same border point are themselves connected.

## Worked example

**Step 1.** Points on a line at $0,0.5,1,1.5$ and a far point at $10$; $\varepsilon=0.6$, $m=2$.
**Step 2.** Neighbourhoods: each of the first four contains two points, so all are core and connected.
**Step 3.** The point at $10$ has no neighbour within $0.6$, so it is noise.

**Answer.** one cluster of four points and one noise point.

**Check.** Lowering $\varepsilon$ to $0.3$ makes every point its own cluster of size one, below $m$, so all become noise; the result depends strongly on the parameters.

### Common mistake

choosing $\varepsilon$ from the overall scale of the data; the neighbourhood radius must match the density of each cluster, which differs across a dataset.
