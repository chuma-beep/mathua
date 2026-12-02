# Initial value problems for antiderivatives

This lesson develops initial value problems for antiderivatives through three connected ideas. Work through the sections in order and check each example before moving on.

## From a rate to a family of functions

An antiderivative recovers a function from its derivative, but only up to an additive constant. The constant represents a vertical shift and does not change the derivative.

Write the general antiderivative with a plus C. The family contains every function with the given derivative. A graph of the family is a stack of parallel curves.

The indefinite integral sign denotes the whole family. A definite integral denotes one number. Keeping the two notations separate avoids confusion later.

## Using an initial condition

An initial condition gives the value of the function at one input. Substitute that input and value into the general antiderivative and solve for the constant.

After the constant is known, the solution is unique on the interval where the antiderivative is valid. State that interval when the function has a restricted domain.

Check the answer by differentiating it and by substituting the initial input. Both checks should recover the original data.

## Second-order initial value problems

When the second derivative is given, integrate once to obtain the first derivative and again to obtain the function. Each integration introduces a constant.

Two initial conditions are therefore needed, typically the value of the function and the value of its derivative at the same input. Use the derivative condition first.

This pattern is the simplest differential equation. The same idea extends to higher derivatives, where one condition is needed for each integration.

## Theorem (Recovering a function from its rate)

If \(y'=f\) on an interval and \(y(x_0)=y_0\), then
\[
y(x)=y_0+\int_{x_0}^{x} f(t)\,dt.
\]
This is the unique solution with that initial value.

## Proof

The displayed function has derivative \(f\) by the fundamental theorem, and it equals \(y_0\) at \(x=x_0\). If \(y_1\) and \(y_2\) are two solutions, then \((y_1-y_2)'=0\), so by the mean value theorem \(y_1-y_2\) is constant; the shared initial value makes the constant zero.

## Worked example

Solve \(y'=3x^2\) with \(y(1)=4\). Every antiderivative is \(x^3+C\). The condition gives \(1+C=4\), so \(C=3\) and \(y=x^3+3\).

**Answer.** \(y=x^3+3\).

**Check.** Differentiating gives \(3x^2\), and \(y(1)=1+3=4\).

### Common mistake

The constant \(C\) is not free once an initial value is given. A common error is to write \(y=x^3+C\) and then substitute \(x=1\) into \(x^3\) alone, obtaining \(C=4\) instead of \(C=3\).
