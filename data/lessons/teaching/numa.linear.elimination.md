# Gaussian Elimination

**Gaussian elimination:** solve a linear system by using each equation to eliminate one unknown from the equations below it, then back-substitute.

## Clearing below the pivot

Elimination takes the first unknown and uses the first equation as a pivot to remove it from every equation below. The same is then done for the second unknown with the second equation, and so on, until the system is upper triangular. Each step subtracts a multiple of the pivot row, chosen so that the target entry becomes zero.

## Worked: a two-by-two system

For the system with coefficients two and one in the first row and one and three in the second, the pivot is two. Subtracting half the first row from the second removes the first unknown and leaves a single equation for the second, giving it the value three. Back-substitution then gives the first unknown the value one.

## Cost and the back substitution

Elimination on n equations costs about one third of n cubed operations, and back-substitution costs about one half of n squared, so the elimination dominates for large systems. The method is direct: it finishes in a fixed number of steps rather than iterating. Its accuracy depends on the size of the pivots, which is why pivoting matters.

## Theorem (Gaussian elimination is backward stable with pivoting)

Gaussian elimination factors $A=LU$ and solves two triangular systems; with partial pivoting the computed solution satisfies $(A+\delta A)\hat x=b$ with $\|\delta A\|_\infty\le c\,n\,\rho\,\varepsilon\|A\|_\infty$, where $\rho$ is the growth factor and $c$ a modest constant.

## Proof

Each elimination step is a rank-one update whose rounding error is bounded by $\varepsilon$ times the magnitude of the entries involved; accumulating the $n$ steps gives a bound proportional to the largest entry appearing, which is the growth factor $\rho$ multiplied by $\|A\|$. The resulting $\delta A$ is what the backward-error interpretation requires, and the triangular solves add only lower-order terms.

## Worked example

**Step 1.** Solve $\begin{pmatrix}4&1\\1&3\end{pmatrix}x=(1,2)$.
**Step 2.** Multiplier $1/4$: the second row becomes $(0,\,2.75)$ with right side $2-0.25=1.75$.
**Step 3.** Back substitution: $x_2=1.75/2.75=0.63636$, then $4x_1=1-0.63636$ gives $x_1=0.09091$.

**Answer.** $x=(0.09091,\,0.63636)$, that is $(1/11,\,7/11)$.

**Check.** $4/11+7/11=1$ and $1/11+21/11=2$, both exact.

### Common mistake

dividing by a pivot that is zero without exchanging rows, which aborts a solvable system.
