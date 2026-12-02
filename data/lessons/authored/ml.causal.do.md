# The do-calculus

The do-calculus turns an intervention into an ordinary conditional probability when the graph allows it. It has three rules, each licensed by a graphical condition.

## The intervention

Setting a variable to a value removes the edges into it. The resulting graph describes the post-intervention distribution.

## The rules

Three rules insert or delete observations and interventions. Each rule requires a d-separation statement in a mutilated graph.

## Identifiability

A causal effect is identifiable when the rules reduce it to observed quantities. If no sequence applies, the effect is not identified by the graph.

To check your understanding, cut the incoming edges, apply rule one and reduce to observables.

The do-calculus is algebra for interventions, with graph conditions as side premises.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the do-operator truncates the graph)

For an intervention setting $X=x$, the post-intervention distribution is $p(y\mid do(X=x))=\sum_{z}p(y\mid x,z)p(z)$, obtained by deleting the edges into $X$ and fixing $X=x$; the conditional $p(y\mid x)$ differs from it whenever a confounder exists.

## Proof

The truncated factorisation sets the term $p(x\mid\mathrm{pa}(x))$ to a point mass at $x$ and leaves every other conditional unchanged, since intervening on $X$ changes only the mechanism that generates $X$. Summing out the remaining variables gives the stated expression. In the observational conditional the confounder remains correlated with $X$, which is why the two differ.

## Worked example

**Step 1.** Confounder $Z$ with $p(z=1)=0.5$, $X=Z$ almost surely, and $Y=X+Z$.
**Step 2.** Observational $p(y\mid x=1)$ averages over $z$ weighted by $p(z\mid x=1)$, which is $z=1$ with probability near 1, so the mean is about 2.
**Step 3.** Interventional $p(y\mid do(x=1))$ averages over $p(z)$, giving mean $1+0.5=1.5$.

**Answer.** observational mean about 2 against interventional 1.5.

**Check.** The gap is exactly the average confounder effect, which the observational conditional includes and the intervention does not.

### Common mistake

reading a regression coefficient as a causal effect; coefficients encode observational conditionals, not interventions.
