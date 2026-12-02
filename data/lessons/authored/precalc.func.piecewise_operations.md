# Operating on piecewise functions

Piecewise functions are combined branch by branch. The sum or product is defined only where both functions are defined.

## Combining branches

Evaluate each function on the branch that contains the input. Add or multiply the two values. The result is the value of the combined function at that input.

## Common domain

The domain of a sum or product is the intersection of the two domains. A point outside either domain is outside the combined domain. The branch formulas do not repair a missing input.

## Reading the result

A piecewise result may have a jump at a branch boundary. The combined function inherits both jumps. Check the boundary points separately when the question asks for continuity.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (combining piecewise functions uses the finer partition)

If $f$ is defined by branches on a partition $\{I_j\}$ and $g$ by branches on $\{J_k\}$, then $f+g$, $fg$ and $f/g$ are piecewise on the common refinement $\{I_j\cap J_k\}$, taking the sum, product or quotient of the two branch formulas, and the domain excludes points where the denominator branch is zero.

## Proof

Each intersection $I_j\cap J_k$ is an interval on which both $f$ and $g$ have a single fixed formula, so the combination has a single formula there. The union of these intersections is the intersection of the domains, because every point lies in exactly one $I_j$ and one $J_k$. Zeros of $g$ remove points from the quotient's domain.

## Worked example

**Step 1.** Let $f(x)=x$ for $x<1$ and $2$ for $x\ge 1$.

**Step 2.** Let $g(x)=1$ for $x<0$ and $x$ for $x\ge 0$.

**Step 3.** Refine at the sorted breakpoints $0$ and $1$, giving three pieces.

**Step 4.** Add on each piece: $x+1$ for $x<0$, $2x$ for $0\le x<1$, $2+x$ for $x\ge 1$.

**Answer.** $(f+g)(x)=x+1$ on $(-\infty,0)$, $2x$ on $[0,1)$, and $x+2$ on $[1,\infty)$.

**Check.** At $x=0.5$ both original branches are $x$ and $x$, so the sum $1$ equals $2(0.5)$.

### Common mistake

Adding the branches that look most natural at the test point instead of splitting at every breakpoint. A missing breakpoint silently uses one formula on both sides of it.
