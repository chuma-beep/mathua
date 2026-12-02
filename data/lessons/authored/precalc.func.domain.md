# The domain of a function

The domain of a function is the set of inputs for which its rule produces a real output. Two restrictions do most of the work: division by zero and even roots of negative numbers.

## Denominators

A denominator may not vanish. Solving the denominator equal to zero removes those inputs from the domain.

## Even roots

An even root needs a non-negative radicand. The inequality that makes the radicand non-negative gives the domain.

## Logarithms

A logarithm needs a positive argument, so its domain is the solution set of the argument being positive.

To check your understanding, find excluded inputs, set the radicand non-negative and require a positive argument.

Intersect every restriction, because an input must satisfy all of them at once.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (determining a domain)

The natural domain of a formula is the set of real inputs for which every operation in it is defined: denominators must be nonzero, even roots need non-negative radicands and logarithms need positive arguments.

## Proof

Each real operation is defined on a specific set: division on nonzero denominators, the principal even root on non-negative radicands, the real logarithm on positive arguments. A composite expression is defined exactly where every operation in it is applied to an input in its own domain, so the domain is the intersection of those conditions, and no further input is excluded because none of the operations fails elsewhere.

## Worked example

Find the domain of $f(x) = \frac{\sqrt{x-1}}{x-3}$.

**Step 1.** The root needs $x-1 \ge 0$, so $x \ge 1$.

**Step 2.** The denominator needs $x-3 \ne 0$, so $x \ne 3$.

**Step 3.** Intersect: $[1,3)\cup(3,\infty)$.

**Answer.** $[1,3)\cup(3,\infty)$.

**Check.** Test $x=1$: $f(1) = 0/(-2) = 0$, defined. Test $x=3$: the denominator vanishes. Test $x=0.5$: the root is imaginary. The three tests match the stated set.

### Common mistake

Writing $x \ge 1$ and stopping. The denominator excludes a single point inside that interval, and a domain written as one interval silently admits an undefined value.
