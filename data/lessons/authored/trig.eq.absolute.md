# Equations with absolute values of trigonometric functions

An absolute value in a trigonometric equation removes the sign of the ratio, so the equation splits into the ratio equal to a positive value and to its negative.

## Both signs of the inside

The split into two equations is the whole method. For \(|\sin x| = 1/2\) there are two equations
to solve. One is \(\sin x = 1/2\), giving 30 and 150 degrees; the other is \(\sin x = -1/2\),
giving 210 and 330 degrees. That is four solutions in a single turn.

## A full turn of solutions

Sine and cosine each reach a value twice per turn. The absolute value doubles that count to four.
For \(|\cos x| = \sqrt{3}/2\) the angles are 30, 150, 210 and 330 degrees. The extreme cases
collapse: \(|\sin x| = 1\) gives only 90 and 270 degrees, while \(|\cos x| = 1\) gives only 0 and
180 degrees, because a peak is touched once per half turn.

## The tangent case

Tangent is different, since it runs through every real value once per half turn. The equation
\(|\tan x| = 1\) splits into \(\tan x = 1\) at 45 and 225 degrees and \(\tan x = -1\) at 135 and
315 degrees, still four angles in a turn. A value above the range of the ratio gives nothing:
\(|\sin x| = 2\) has no solution, because no angle has a sine of magnitude 2.

Check the range of the ratio before splitting.

## Theorem (Equations with absolute values)

An equation involving $|\sin\theta|$ or $|\cos\theta|$ is solved by solving the two sign cases and taking the union, then verifying against the original.

## Proof

$|x| = c$ with $c \ge 0$ is equivalent to $x = c$ or $x = -c$. Applying this to the trigonometric expression splits the equation into two ordinary equations whose solution sets are unioned. When the absolute value contains several terms, the split must be done at the zeros of the inner expression, and each piece is solved on its interval.

## Worked example

Solve $|\sin\theta| = 1/2$ for $\theta \in [0, 2\pi)$.

**Step 1.** Case $\sin\theta = 1/2$ gives $\pi/6$ and $5\pi/6$.

**Step 2.** Case $\sin\theta = -1/2$ gives $7\pi/6$ and $11\pi/6$.

**Step 3.** All four satisfy the absolute value.

**Answer.** $\theta \in \{\pi/6, 5\pi/6, 7\pi/6, 11\pi/6\}$.

**Check.** Each angle has sine $\pm1/2$, whose absolute value is $1/2$, and these are the only such points in the interval.

### Counterexample

Dropping the negative case loses half the solutions, and the loss is systematic. Solving $|\cos\theta| = 1/2$ with only $\cos\theta = 1/2$ gives $\pi/3$ and $5\pi/3$, missing $2\pi/3$ and $4\pi/3$, where the cosine is $-1/2$. The absolute value doubles the solution set on a full turn, and ignoring the second case halves it.
