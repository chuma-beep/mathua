# Evaluating a Piecewise Function

**Piecewise function:** a function defined by different formulas on different parts of its domain, with the branch chosen by which part the input lies in.

## Choosing the branch

A piecewise function gives several formulas and a rule that says which formula applies where. To evaluate it at a point you first decide which part of the domain the input belongs to, then use the formula for that part and nothing else. The boundary points need care: a strict inequality sends the boundary to the other branch, and a non-strict one keeps it. Reading the conditions in order and stopping at the first true one is the safe habit.

## Evaluating a two-piece rule

For a rule that uses one linear expression below zero and another at zero and above, the input decides the branch and the arithmetic is then ordinary. A negative input goes to the first expression; a zero or positive input goes to the second. The value at the boundary belongs to the branch whose inequality includes it, which is why the convention a textbook chooses must be read rather than assumed.

## Where piecewise functions appear

Piecewise definitions describe anything that changes behaviour at a threshold: a tax bracket, a shipping rate that jumps after a weight, a cell phone plan with a monthly allowance, or a temperature in Fahrenheit below freezing. They also make the absolute value a piecewise function, because the sign of its input decides which of two expressions is used. The idea is the same in each case: the formula is local, and the domain tells you where.

## Theorem (piecewise rules and continuity at joins)

A piecewise function applies the branch whose condition holds; it is continuous at a join when the one-sided limits from the two branches agree there.

## Worked example

**Step 1.** For $x<1$ the branch is $x^2$, whose limit as $x\to1^-$ is $1$.
**Step 2.** For $x\ge1$ the branch is $2x-1$, whose value at $x=1$ is $1$.
**Step 3.** The limits agree, so the function is continuous at the join; replacing the second branch by $3x-2$ keeps $f(1)=1$ but changes the slope, so continuity is preserved while the derivative jumps.

**Answer.** The function is continuous at $x=1$ with $f(1)=1$.

**Check.** At $x=0.99$ the value is $0.9801$ and at $x=1.01$ it is $1.02$, both close to 1.

### Common mistake

Assuming a piecewise definition must be discontinuous, or using one branch outside its condition.
