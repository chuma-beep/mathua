# Average treatment effects

The average treatment effect is the mean difference between treated and control potential outcomes. It is the most common single-number summary of a causal question.

## The definition

The effect is the mean treated outcome minus the mean control outcome. It averages over the whole population, not only the treated.

## The ATT

The effect on the treated restricts the average to treated units. It differs from the ATE whenever the effect is heterogeneous.

## Estimation

Randomisation makes the difference in means unbiased. Observational data needs adjustment before the same difference is meaningful.

To check your understanding, average the treated outcomes, restrict to the treated and randomise.

The ATE is one number, and it hides the heterogeneity it averages.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (average treatment effects are defined from potential outcomes)

With potential outcomes $Y(1),Y(0)$, the individual effect is $Y(1)-Y(0)$, the ATE is $E[Y(1)-Y(0)]$, the ATT is $E[Y(1)-Y(0)\mid X=1]$ and the CATE is $E[Y(1)-Y(0)\mid Z=z]$; randomisation identifies the ATE because it makes treatment independent of the potential outcomes.

## Proof

Randomisation gives $(Y(1),Y(0))\perp X$, so $E[Y\mid X=1]=E[Y(1)]$ and $E[Y\mid X=0]=E[Y(0)]$; the difference of the observed means is therefore the ATE. Without randomisation the two expectations involve different distributions of the potential outcomes, and the difference is contaminated by selection.

## Worked example

**Step 1.** Treated mean 7, control mean 4.
**Step 2.** Under randomisation the ATE estimate is $7-4=3$.
**Step 3.** If treatment were given only to high-ability units, the same difference would mix the effect with the ability gap.

**Answer.** ATE estimate $3$ under randomisation.

**Check.** The estimate is unbiased because both group means estimate the corresponding potential-outcome mean over the same population.

### Common mistake

reporting the ATE when the policy affects only the treated; the relevant quantity is then the ATT, which can differ.
