# The backdoor criterion

The backdoor criterion names the covariate sets that identify a causal effect by adjustment. A valid set blocks every backdoor path and contains no descendant of the treatment.

## Blocking

Every path from treatment to outcome that starts with an arrow into the treatment must be blocked. Conditioning on a non-collider on the path blocks it.

## Descendants

A descendant of the treatment carries part of the effect. Conditioning on it removes part of the effect as well as the confounding.

## Minimal sets

A minimal sufficient set has no redundant member. Removing any member leaves a backdoor path open.

To check your understanding, find a backdoor path, identify descendants and remove a member.

The backdoor criterion is the graph-theoretic test for a valid adjustment set.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the backdoor criterion identifies an adjustment set)

A set $Z$ satisfies the backdoor criterion relative to $(X,Y)$ if no element of $Z$ is a descendant of $X$ and $Z$ blocks every path between $X$ and $Y$ that contains an arrow into $X$; then $p(y\mid do(x))=\sum_zp(y\mid x,z)p(z)$.

## Proof

Blocking the backdoor paths removes the non-causal association, so within each level of $Z$ the only remaining association between $X$ and $Y$ is through the causal path. Averaging over the marginal distribution of $Z$ reweights the strata back to the population, giving the interventional distribution. Excluding descendants of $X$ prevents adjusting away part of the effect.

## Worked example

**Step 1.** Graph $Z\to X\to Y$ and $Z\to Y$.
**Step 2.** The path $X\leftarrow Z\to Y$ enters $X$ through an arrow, so it is a backdoor path.
**Step 3.** $Z$ blocks it and is not a descendant of $X$, so $\{Z\}$ is a valid adjustment set.

**Answer.** adjust for $Z$ alone; no further variables are needed.

**Check.** Adjusting for $Z$ removes the path and leaves the direct effect along $X\to Y$, which the formula then averages correctly.

### Common mistake

adjusting for a collider on a path; that opens a new association and creates bias where none existed.
