# Line parallelism and perpendicularity

Parallel lines never meet and share a slope. Perpendicular lines meet at a right angle and have slopes whose product is minus one.

## Parallel test

Two non-vertical lines are parallel exactly when their slopes are equal. Vertical lines are parallel to each other.

## Perpendicular test

A line with slope m is perpendicular to every line with slope minus one over m. A horizontal line is perpendicular to every vertical line.

## Building a line

Use the required slope through a given point in point-slope form, then rearrange if standard form is wanted.

To check your understanding, compare slopes, negate the slope and choose the slope.

Perpendicularity is a negative reciprocal, not a negative slope.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (parallel and perpendicular slopes)

Two non-vertical lines are parallel exactly when their slopes are equal, and perpendicular exactly when their slopes multiply to $-1$.

## Proof

Translate both lines so that one passes through the origin; translation does not change either slope. If the slopes are equal, the lines have the same direction vector $(1,m)$, so they are parallel or identical. If the slopes multiply to $-1$, the direction vectors $(1,m_1)$ and $(1,m_2)$ have dot product $1 + m_1m_2 = 0$, so they are orthogonal, and a line is perpendicular to another exactly when their directions are. Conversely a perpendicular direction has dot product zero, forcing $m_1m_2 = -1$.

## Worked example

Decide whether $3x-2y=5$ and $6x-4y=11$ are parallel, and find the slope of a line perpendicular to both.

**Step 1.** Solve each for $y$: $y = \frac{3}{2}x - \frac{5}{2}$ and $y = \frac{3}{2}x - \frac{11}{4}$.

**Step 2.** The slopes are both $\frac{3}{2}$, so the lines are parallel.

**Step 3.** A perpendicular slope satisfies $m\cdot\frac{3}{2} = -1$, so $m = -\frac{2}{3}$.

**Answer.** Parallel, with perpendicular slope $-\frac{2}{3}$.

**Check.** The two intercepts $-\frac{5}{2}$ and $-\frac{11}{4}$ differ, so the lines are distinct rather than the same line written twice.

### Common mistake

Concluding that equal slopes mean the same line. Equal slopes mean parallel; identical intercepts are needed for the lines to coincide.
