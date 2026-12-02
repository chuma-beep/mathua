# Hall's marriage theorem

Hall's theorem characterises when a bipartite graph has a matching that covers one whole side.

## The condition

A bipartite graph with sides \(A\) and \(B\) has a matching covering \(A\) exactly when every subset \(S\subseteq A\) has at least \(|S|\) neighbours in \(B\). The condition is necessary because a matching sends distinct vertices to distinct neighbours.

## Deficiency

When the condition fails, the largest matching leaves \(|A|-\max_S(|S|-|N(S)|)\) vertices of \(A\) unmatched. The deficit is the worst shortfall of neighbourhoods.

## Regular bipartite graphs

A \(k\)-regular bipartite graph with equal sides satisfies Hall's condition for every \(k\ge 1\), so it has a perfect matching. Repeating the argument after removing a perfect matching decomposes the edges into \(k\) perfect matchings.

To check your understanding, pick a subset of one side, find the worst subset and verify Hall on a regular graph.

A matching covering one side exists exactly when no subset of that side is short of neighbours.

## Theorem (Hall's marriage theorem)

A bipartite graph with parts $X,Y$ has a matching saturating $X$ if and only if $|N(S)|\ge|S|$ for every $S\subseteq X$.

## Proof

Necessity is immediate: the matched partners of $S$ lie in $N(S)$ and are distinct. For sufficiency, induct on $|X|$. If every proper $S$ satisfies $|N(S)|\ge|S|+1$, match any $x$ to a neighbour and delete both, and the hypothesis survives. Otherwise some proper $S$ has $|N(S)|=|S|$; match $S$ into $N(S)$ by induction and then match $X\setminus S$ into $Y\setminus N(S)$, whose neighbourhoods avoid $N(S)$ and still satisfy Hall.

## Worked example

**Step 1.** $X=\{1,2,3\}$, $Y=\{a,b,c\}$ with edges $1a,1b,2a,3b,3c$.
**Step 2.** Check $S=\{1,2\}$: $N=\{a,b\}$, size 2, fine; $S=\{1,2,3\}$: $N=\{a,b,c\}$, size 3.
**Step 3.** The matching $1b,2a,3c$ saturates $X$.

**Answer.** A perfect matching exists.

**Check.** Removing the condition for $S=\{1,2\}$ would allow $1a,2a$ and then 1 or 2 is unmatched; the equality case is exactly where the proof splits.

### Common mistake

checking only the whole set $X$; a smaller deficient set is what blocks a matching.
