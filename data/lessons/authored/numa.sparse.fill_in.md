# Fill-in

Elimination on a sparse matrix creates nonzeros where the original had zeros. That fill-in, not the original sparsity, decides the cost of a sparse factorisation.

## Where it comes from

Eliminating a pivot couples every pair of its remaining neighbours. A pivot with many neighbours therefore turns a sparse block dense.

## Counting it

The factors hold more entries than the original matrix. Fill is the factor count minus the original nonzero count, and it depends on the elimination order.

## Control

Ordering heuristics and symbolic factorisation predict fill before any floating-point work. A good order can change the cost by orders of magnitude.

To check your understanding, eliminate a pivot, count the factor entries and predict fill symbolically.

Fill is the hidden cost that separates a sparse method from a dense one.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (elimination creates fill outside the original pattern)

Eliminating entry $(i,j)$ can make positions $(i,k)$ and $(k,j)$ nonzero for every $k$ coupled to both; the number of nonzeros in the factors can exceed those of $A$ by a large factor, and the ordering of the elimination controls how much fill appears.

## Proof

The update $a_{ij}\leftarrow a_{ij}-a_{ik}a_{kj}/a_{kk}$ is nonzero whenever both $a_{ik}$ and $a_{kj}$ are, even if $a_{ij}$ started at zero. This is the graph interpretation: eliminating vertex $k$ makes all its neighbours a clique, so fill is exactly the set of edges added by this closure. Choosing a vertex of minimal degree first adds the fewest edges, which is the minimum-degree heuristic.

## Worked example

**Step 1.** $A$ with a dense first row and column and diagonal elsewhere (an arrow matrix), eliminate the arrow tip first.
**Step 2.** Every pair of the remaining $n-1$ vertices becomes coupled, so the factor has about $n^2/2$ nonzeros from an original $2n$.
**Step 3.** Eliminating a diagonal vertex first adds no fill at all.

**Answer.** original $2n$ nonzeros, factor about $n^2/2$ if the arrow tip goes first, $2n$ if a leaf goes first.

**Check.** At $n=100$ that is 200 against 5000, a factor of 25, purely from the ordering.

### Common mistake

factoring a sparse matrix in natural order and concluding it is dense; the fill is an artefact of the ordering, not of the matrix.
