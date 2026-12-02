# The Lebesgue differentiation theorem

The Lebesgue differentiation theorem says the average of an integrable function over small intervals converges to the function at almost every point.

## Averages over intervals

The average of a linear function over an interval is its value at the midpoint. The midpoint is the average of the endpoints. The integral divided by the length gives the average.

## Derivative of an integral

The derivative of the integral of a continuous function recovers the function. This is the fundamental theorem of calculus. The Lebesgue version extends it to integrable functions almost everywhere.

## Lebesgue points

A point is a Lebesgue point when the averages shrink to the function value. Almost every point has this property. The polynomial examples are Lebesgue points everywhere.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Lebesgue differentiation theorem)

Let $f \in L^1_{\mathrm{loc}}(\mathbb{R}^n)$. Then for almost every $x$, $\lim_{r \to 0}\frac{1}{m(B(x,r))}\int_{B(x,r)} f(y)\,dy = f(x)$.

## Proof

It suffices to prove the weak-type bound for the Hardy–Littlewood maximal function $Mf(x) = \sup_r \frac{1}{m(B(x,r))}\int_{B(x,r)}|f|$, namely $m(\{Mf > \lambda\}) \le \frac{C}{\lambda}\|f\|_1$, proved by a covering lemma that selects disjoint balls from a family. Given the weak-type bound, approximate $f$ in $L^1$ by continuous functions, for which the averages converge everywhere, and use the bound on the difference to show the set where convergence fails has measure zero.

## Worked example

Check the theorem at a point of continuity of $f = \mathbf{1}_{[0,1]}$.

**Step 1.** At $x = 1/2$ the average over $B(x,r)$ for small $r$ is exactly $1$, since the ball stays inside $[0,1]$.

**Step 2.** The limit is $1 = f(1/2)$.

**Step 3.** At $x = 0$, averages over $( -r, r)$ equal $r/(2r) = 1/2$, which is the average of the one-sided values.

**Answer.** The averages converge to $f$ at every point where $f$ is continuous, and fail only on the discontinuity set.

**Check.** The discontinuity set $\{0,1\}$ has measure zero, consistent with the "almost every" conclusion.

### Counterexample

The theorem is false at points of a null set, and the discontinuity can be genuine. For $f = \mathbf{1}_{\mathbb{Q}}$ no point has the limit, since every ball contains rationals and irrationals, yet $f = 0$ almost everywhere and the averaging identity holds almost everywhere by the theorem. The exceptional set is null but nonempty and dense, so pointwise convergence is genuinely weaker than the almost-everywhere statement.
