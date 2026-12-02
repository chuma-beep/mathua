# Algorithmic stability

Algorithmic stability bounds generalisation by how much the output changes when one training point is replaced. It avoids capacity measures entirely.

## Replace-one stability

Change one point and compare the two outputs. A small expected change implies a small generalisation gap.

## The bound

The gap is at most twice the stability parameter plus a confidence term. Regularisation usually supplies the stability.

## The appeal

Stability applies to any algorithm, including those with unbounded VC dimension. The price is a bound that can be loose in practice.

To check your understanding, replace a point, double the parameter and skip the capacity.

Stability measures sensitivity to a single training point.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (uniform stability bounds generalisation)

An algorithm is $\beta$-uniformly stable if replacing one training example changes the loss of the output hypothesis by at most $\beta$ everywhere; then with probability $1-\delta$,
$$R(\hat h)\le\hat R_n(\hat h)+2\beta+(4n\beta+1)\sqrt{\frac{\log(1/\delta)}{2n}}.$$

## Proof

Use McDiarmid's inequality on the function that maps the sample to the generalisation gap, whose bounded differences follow from stability: changing one example changes the empirical risk by at most $\beta/n$ and the true risk by at most $\beta$. The expectation of the gap is bounded by $2\beta$ using a leave-one-out argument that couples the empirical and true risks through the stability condition.

## Worked example

**Step 1.** Regularised least squares with $\beta=0.01$, $n=1000$, $\delta=0.05$.
**Step 2.** The concentration term is $(40+1)\sqrt{2.996/2000}=41(0.0387)=1.587$.
**Step 3.** The bound is $\hat R_n+0.02+1.587$.

**Answer.** the bound is dominated by the concentration term, about $1.61$ above the empirical risk.

**Check.** With $n=10^5$ the concentration term falls to $0.164$, so the bound becomes informative at scale.

### Common mistake

claiming stability from a small change in the loss on the training set alone; uniform stability is about every possible test point.
