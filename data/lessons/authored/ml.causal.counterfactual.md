# Counterfactuals

A counterfactual asks what would have happened to a unit under a treatment it did not receive. It is a unit-level quantity, not an average.

## Potential outcomes

Each unit has one outcome under treatment and one under control. Only one is observed, which is the fundamental problem of causal inference.

## The individual effect

The individual effect is the difference of the two potential outcomes. It is never observed directly.

## Assumptions

Stable unit treatment value and consistency connect the observed outcome to the potential outcomes. Without them the notation has no empirical content.

To check your understanding, write both outcomes, subtract the outcomes and state SUTVA.

Counterfactuals are potential outcomes indexed by treatment.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (counterfactuals need consistency and no interference)

The observed outcome satisfies $Y=XY(1)+(1-X)Y(0)$ under consistency, and SUTVA rules out interference between units; without these assumptions the potential outcomes are not tied to the observed data and no effect is identified.

## Proof

Consistency says the observed outcome is the potential outcome corresponding to the treatment actually received, which is what makes the observed mean an estimate of $E[Y(x)\mid X=x]$ rather than of something else. SUTVA says a unit's outcome depends only on its own treatment, so the potential outcomes are well defined without reference to the assignment of others. Together they connect the hypothetical quantities to the data.

## Worked example

**Step 1.** A vaccine trial with transmission between participants.
**Step 2.** A participant's outcome depends on whether their contacts were vaccinated.
**Step 3.** SUTVA fails, so the per-unit potential outcomes are not defined by that unit's assignment alone.

**Answer.** the trial measures a total effect that includes indirect protection, not the individual effect.

**Check.** Clustered randomisation makes the cluster the unit, restoring SUTVA at the cluster level.

### Common mistake

ignoring spillovers in a marketplace experiment; treating units as independent when they interact biases every estimate.
