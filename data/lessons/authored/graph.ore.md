# Ore's theorem

Ore's theorem relaxes Dirac's condition from every vertex to every nonadjacent pair. A degree sum of n is enough.

## The degree-sum condition

If every pair of nonadjacent vertices \(u,v\) satisfies \(d(u)+d(v)\ge n\), the graph is Hamiltonian. Adjacent pairs are exempt because the edge already joins them.

## Ore closure

Repeatedly joining nonadjacent pairs whose degree sum reaches \(n\) gives the closure of the graph. Ore's theorem says the closure is Hamiltonian exactly when the original graph is.

## Comparing the hypotheses

Dirac's condition implies Ore's, because two degrees of at least \(n/2\) sum to at least \(n\). The converse fails, so Ore's theorem covers strictly more graphs.

To check your understanding, identify a nonadjacent pair, join a qualifying pair and derive Ore from Dirac.

Pairing the degrees of nonadjacent vertices is weaker than bounding every degree, and still forces a spanning cycle.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Ore's theorem)

If $G$ has $n\ge3$ and $d(u)+d(v)\ge n$ for every pair of non-adjacent vertices $u,v$, then $G$ is Hamiltonian.

## Proof

Take a longest path $v_1,\dots,v_k$ and suppose $k<n$. Then $v_1$ and $v_k$ are non-adjacent to everything outside the path, so their degrees are at most $k-1$ each, contradicting $d(v_1)+d(v_k)\ge n>k-1+k-1$ when $k\le n-1$ only if $n\le2k-2$; the sharper argument shows a longest path can be closed into a cycle using the degree condition, and then maximality forces the cycle to be spanning.

## Worked example

**Step 1.** $n=5$: the condition asks $d(u)+d(v)\ge5$ for non-adjacent pairs.
**Step 2.** $C_5$ satisfies it with $2+2=4<5$, so Ore does not apply, yet $C_5$ is Hamiltonian.
**Step 3.** $K_5$ minus one edge has degrees 4,4,3,3,3: the only non-adjacent pair sums to 6.

**Answer.** Ore is sufficient but not necessary; $C_5$ is a counterexample to necessity.

**Check.** For the missing-edge graph, the non-adjacent pair has degrees 3 and 3, sum 6 at least 5, so the theorem guarantees a Hamiltonian cycle, which exists.

### Common mistake

reading Ore as an equivalence; Dirac and Ore give sufficient conditions only.
