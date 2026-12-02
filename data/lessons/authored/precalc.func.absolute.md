# Absolute value functions

The absolute value function returns the distance of its input from zero. Its graph is a V shape with a corner at the input where the expression inside vanishes.

## Piecewise form

The rule splits at the zero of the inner expression: one linear piece with a positive sign and one with a negative sign.

## Transformations

Shifts, stretches and reflections move the vertex and change the steepness of the two arms without changing the corner.

## Equations

An equation with one absolute value splits into two linear equations, one for each sign, and both must be checked in the original equation.

To check your understanding, find the zero, move the vertex and split the signs.

The corner is where the two pieces meet, so it is the natural anchor for every sketch.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (absolute value inequalities)

$|u| \le a$ with $a \ge 0$ is equivalent to $-a \le u \le a$, and $|u| \ge a$ is equivalent to $u \le -a$ or $u \ge a$.

## Proof

By definition $|u| = u$ when $u \ge 0$ and $|u| = -u$ when $u<0$. For the first claim, $|u| \le a$ says both $u \le a$ (true automatically when $u<0$, and the stated bound when $u\ge0$) and $-u \le a$, which is $u \ge -a$. For the second, $|u| \ge a$ fails the first condition, so it holds exactly when $u>a$ or $u<-a$, with equality included.

## Worked example

Solve $|2x-5| < 3$.

**Step 1.** Rewrite as a double inequality: $-3 < 2x-5 < 3$.

**Step 2.** Add $5$ throughout: $2 < 2x < 8$.

**Step 3.** Divide by the positive $2$: $1 < x < 4$.

**Answer.** $(1,4)$.

**Check.** Test $x=2$: $|4-5| = 1 < 3$. Test $x=4$: $|8-5| = 3$, not less than $3$, so the endpoint is excluded. Both agree.

### Common mistake

Writing $2x-5 < 3$ only. The absolute value hides two cases, and keeping just one loses half the solution set.
