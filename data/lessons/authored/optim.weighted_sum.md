# Weighted-sum scalarisation

A weighted sum turns several objectives into one by giving each a weight. Minimising the sum returns a point on the front.

## The scalarisation

The combined objective is the sum of each weight times its objective. Minimising it for positive weights returns a Pareto optimal point.

## Supported points

Every weighted-sum optimum is Pareto optimal, but not every Pareto point is the optimum of any weighted sum. Points hidden in a nonconvex part of the front are unsupported.

## Weights and trade-offs

Along a smooth front the ratio of two weights equals the negative slope between the objectives. Weights therefore encode a local exchange rate.

To check your understanding, form a weighted sum, recognise a supported point and read a slope.

A weighted sum is simple and fast, and it cannot see the nonconvex part of a front.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Minimise \(\lambda x+(1-\lambda)(x-2)^2\) on \([0,2]\) for \(\lambda=0.5\).

**Step 1. Differentiate.** \(0.5-2(0.5)(2-x)=0\), so \(0.5-(2-x)=0\) and \(x=1.5\).

**Step 2. Evaluate both objectives.** \(f_1=1.5\) and \(f_2=0.25\).

**Step 3. Change the weight.** At \(\lambda=0.2\) the derivative is \(0.2-1.6(2-x)=0\), so \(x=1.875\), closer to the second objective's ideal.

**Answer.** The weight traces out a family of supported points, from \((0,4)\) at \(\lambda=1\) to \((2,0)\) at \(\lambda=0\).

**Check.** At \(\lambda=0.5\) both objectives contribute equally to the derivative, which is why the trade-off rate there is one.

## Theorem

Minimising a positive weighted sum yields a Pareto optimal point when the weights are positive, and every minimiser of a convex weighted sum is supported. Points in a nonconvex dent of the front are never produced by any positive weights.

### Common mistake

Believing weights explore the whole front. A nonconvex front has unsupported points that no weighted sum can reach, and the epsilon-constraint method is the standard remedy.
