# Doubling time

Doubling time is the time needed for an exponential quantity to grow by a factor of two. It depends only on the growth rate.

## The doubling formula

For a quantity A times 2 to the t over T, the doubling time is T. After k doubling periods the value is A times 2 to the k. The initial value scales the result but does not change T.

## Time from a rate

A continuous growth rate r gives a doubling time of ln 2 divided by r. The natural logarithm appears because the growth is continuous. The formula is independent of the starting amount.

## Reading the doubling time

A short doubling time means fast growth. Two successive doublings multiply the quantity by four. The same language applies to decay with a half-life and a negative rate.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (doubling time)

For growth $N(t)=N_0e^{kt}$ with $k>0$, the doubling time is $T=\dfrac{\ln 2}{k}$, independent of $N_0$. For decay with $k<0$ the half-life is $\dfrac{\ln 2}{|k|}$.

## Proof

Doubling means $N(T)=2N_0$, so $N_0e^{kT}=2N_0$ and $e^{kT}=2$. Taking logarithms, $kT=\ln 2$, hence $T=\ln 2/k$. The equation for $T$ does not involve $N_0$, so the same time doubles any starting amount. For decay, halving means $e^{kT}=\tfrac12$, giving $T=\ln(1/2)/k=-\ln2/k=\ln2/|k|$.

## Worked example

A population grows at 7% per year, so $k=0.07$. Find the doubling time and compare with the rule of 72.

**Step 1.** Exact: $T=\ln 2/0.07=0.693147/0.07$.

**Step 2.** $T=9.9021$ years.

**Step 3.** Rule of 72: $72/7=10.29$ years.

**Answer.** 9.90 years exactly; the rule of 72 overestimates by about 0.39 years.

**Check.** $e^{0.07\cdot9.9021}=e^{0.69315}=2.000$.

### Common mistake

Dividing 100 by the percentage rate as if growth were linear ($100/7=14.3$ years). Compounding finishes the doubling well before that.
