# Empirical risk minimisation

Empirical risk minimisation chooses the hypothesis with the smallest average loss on the training sample. Generalisation depends on how tightly that average tracks the population risk.

## The average

The empirical risk is a sum of losses divided by the sample size. Every point carries the same weight unless the sample is reweighted.

## The 0-1 loss

Under the 0-1 loss the empirical risk is the misclassification rate. Multiplying by the sample size gives the error count.

## The gap

The gap between empirical and population risk is controlled by capacity. A richer class can drive the empirical risk to zero while widening the gap.

To check your understanding, sum the losses, count mistakes and measure the gap.

ERM is the direct approach, and capacity is what makes it generalise.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (empirical risk minimisation generalises under uniform convergence)

If the hypothesis class $\mathcal H$ satisfies $\sup_{h\in\mathcal H}|\hat R_n(h)-R(h)|\le\varepsilon$ with probability $1-\delta$, then the ERM estimator $\hat h$ satisfies $R(\hat h)\le\inf_{h\in\mathcal H}R(h)+2\varepsilon$ with the same probability.

## Proof

Let $h^*$ minimise the true risk. Then $R(\hat h)\le\hat R_n(\hat h)+\varepsilon\le\hat R_n(h^*)+\varepsilon\le R(h^*)+2\varepsilon$, using uniform convergence at $\hat h$ and at $h^*$ in turn. The first inequality is the uniform bound, the second is the definition of ERM, and the third applies the bound again.

## Worked example

**Step 1.** Uniform deviation $\varepsilon=0.02$, best true risk $0.10$.
**Step 2.** The ERM risk is at most $0.10+0.04=0.14$.
**Step 3.** With $\varepsilon=0.05$ the guarantee weakens to $0.20$.

**Answer.** ERM risk at most $0.14$.

**Check.** The factor two is unavoidable in this argument, because both the selected hypothesis and the optimum must be controlled simultaneously.

### Common mistake

bounding the ERM risk by the empirical risk plus $\varepsilon$ only once; that misses the comparison with the best hypothesis.
