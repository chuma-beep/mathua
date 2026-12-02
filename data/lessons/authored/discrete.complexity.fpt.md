# Fixed-parameter tractability

A problem is fixed-parameter tractable when it can be solved in time \(f(k)\cdot n^{c}\) for a parameter \(k\) and a constant \(c\). The exponential cost is confined to the parameter.

## The definition

FPT requires the input size to appear only polynomially. A running time of \(n^k\) is not FPT because the exponent depends on the parameter.

## Kernels

A kernelisation reduces an instance to one of size bounded by a function of \(k\) in polynomial time. A problem with a kernel is FPT.

## Examples

Vertex cover parameterised by solution size is FPT. Independent set is not known to be, which is why the choice of parameter matters.

To check your understanding, separate parameter from size, reduce in polynomial time and parameterise vertex cover.

Parameterised complexity explains why some NP-hard problems are easy on real instances: the hardness sits in a small parameter that can be isolated.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (vertex cover is fixed-parameter tractable)

Deciding whether a graph has a vertex cover of size at most $k$ can be done in time $O(2^k\,n)$ by a bounded search tree, so the problem is fixed-parameter tractable with respect to $k$.

## Proof

Pick any edge $uv$. Every cover of size at most $k$ must contain $u$ or $v$. Branch into two subproblems: include $u$ (delete $u$ and its incident edges, decrement $k$) or include $v$ (similarly). Each branch reduces $k$ by one, so the recursion tree has depth $k$ and at most $2^k$ leaves, each costing polynomial time for the edge scan. If $k$ reaches 0 with edges remaining, that branch fails; if no edges remain, the chosen vertices form a cover of size at most $k$. Completeness follows because every solution contains one of the two endpoints of the chosen edge.

## Worked example

Decide whether the 5-cycle $C_5$ has a vertex cover of size 2.

**Step 1.** Pick edge $(1,2)$; branch on 1 and on 2.

**Step 2.** Include 1: remaining edges $(2,3),(3,4),(4,5)$; pick $(2,3)$, branch on 2 or 3.

**Step 3.** Include 2 as well: remaining edge $(4,5)$ with budget 0, so fail. Include 3 instead of 2: remaining edge $(4,5)$ with budget 0, fail.

**Step 4.** By symmetry the branch including 2 first also fails.

**Answer.** $C_5$ has no vertex cover of size 2; its minimum is 3.

**Check.** $\alpha(C_5)=2$, and $\tau=n-\alpha=5-2=3$ by the complement identity, confirming the answer. The search explored at most $2^2=4$ leaves.

### Common mistake

FPT is not the same as polynomial: the bound $O(2^k n)$ is exponential in the parameter, and only becomes practical for small $k$. Calling the problem "polynomial" because $n$ appears linearly misreads the parameterised statement.
