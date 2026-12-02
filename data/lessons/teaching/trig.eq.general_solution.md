# General Solutions of Trigonometric Equations

**General solution:** the complete set of angles that satisfy a trigonometric equation, written as the solutions in one period plus whole multiples of the period.

## Why one cycle is not the answer

A trigonometric equation usually has infinitely many solutions, because the functions repeat. Solving in one period gives the base angles, and adding whole periods to each gives the complete set. The period added is 360 degrees for sine and cosine equations and 180 degrees for tangent equations, and each base angle gets its own family. Writing only the base angles is the commonest error, because it reports a fraction of the answer.

## The two-family pattern

An equation in the sine or cosine with a value strictly between minus one and one has two base angles in a full turn, one in each of two quadrants. Each base angle generates its own family, and the two families are distinct even when the base angles look related, as thirty and one hundred fifty degrees do for a sine of one half. The tangent equation has one base angle in a half turn, so it generates a single family with a period of 180 degrees.

## Writing the answer

A general solution is written as the base angle plus the period times an integer, and the integer is understood to range over all whole numbers, negative ones included. Some textbooks write the cosine families as plus or minus a base angle, which is the same set written more compactly. The answer is complete when every solution of the equation appears in exactly one of the families, which is the test to apply before finishing.

## Theorem (General solution form)

Every trigonometric equation has a solution set that is a union of arithmetic progressions with step $2\pi$ (for sine and cosine equations) or $\pi$ (for tangent and cotangent). Writing the general solution means giving one representative per progression and the step.

## Proof

The trigonometric functions are periodic with the stated periods, so if $\theta_0$ is a solution then $\theta_0 + kT$ is a solution for every integer $k$. Conversely, reducing any solution modulo the period lands in a fundamental interval, where the inverse function identifies it with one of the representatives. Hence the solution set is exactly the union of the progressions.

## Worked example

Give the general solution of $\sin(2\theta) = 1/2$.

**Step 1.** $2\theta = \pi/6 + 2k\pi$ or $2\theta = 5\pi/6 + 2k\pi$.

**Step 2.** Divide by $2$: $\theta = \pi/12 + k\pi$ or $\theta = 5\pi/12 + k\pi$.

**Step 3.** The step halves because the argument was doubled.

**Answer.** $\theta \in \{\pi/12 + k\pi,\ 5\pi/12 + k\pi\}$.

**Check.** At $k = 0$ the values give $\sin(\pi/6) = 1/2$ and $\sin(5\pi/6) = 1/2$, and adding $\pi$ to $\theta$ adds $2\pi$ to the argument, preserving the sine.

### Counterexample

The period does not always carry over unchanged, and using $2\pi$ for a doubled argument misses half the solutions. For $\sin 2\theta$ the step in $\theta$ is $\pi$, not $2\pi$; reporting $\theta = \pi/12 + 2k\pi$ only would omit $\theta = 13\pi/12$, where $\sin(13\pi/6) = 1/2$ as well. The argument transformation controls the step.
