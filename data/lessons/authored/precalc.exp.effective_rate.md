# Effective annual rate

The effective annual rate is the single yearly growth factor that matches a nominal rate compounded several times per year. It makes competing offers comparable.

## The formula

With nominal rate r compounded n times per year, the effective rate is one plus r over n, raised to n, minus one.

## Continuous limit

As the compounding count grows without bound the effective rate approaches e to the r minus one.

## Comparison

A higher nominal rate does not always give a higher effective rate, because the compounding frequency also matters.

To check your understanding, divide the nominal rate, take the limit and convert both offers.

Compare offers on the effective rate, because that is the factor that actually multiplies the balance.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (effective annual rate)

If a nominal annual rate $r$ is compounded $n$ times per year, the effective annual rate is
$$\mathrm{EAR}=\left(1+\frac{r}{n}\right)^{n}-1,$$
which increases with $n$ and tends to $e^{r}-1$ as $n\to\infty$.

## Proof

One year contains $n$ periods of growth factor $1+r/n$, so a unit principal becomes $(1+r/n)^n$. Subtracting 1 gives the fractional gain. For monotonicity, the sequence $(1+x/n)^n$ increases in $n$ by the binomial expansion, and its limit is $e^{x}$; putting $x=r$ gives the stated limit.

## Worked example

Nominal 6 percent ($r=0.06$).

**Step 1.** Monthly ($n=12$): $(1+0.005)^{12}=1.061678$, so EAR $=6.1678$ percent.

**Step 2.** Daily ($n=365$): $(1+0.06/365)^{365}=1.061831$, EAR $=6.1831$ percent.

**Step 3.** Continuous: $e^{0.06}-1=0.061837$, EAR $=6.1837$ percent.

**Answer.** 6.17 percent monthly, 6.18 percent daily, at most 6.18 percent continuously.

**Check.** Each figure exceeds 6 percent and the sequence increases toward $e^{0.06}-1$.

### Common mistake

Quoting the nominal rate as the effective one. On 10,000 the difference between 6 percent nominal monthly and simple 6 percent is 16.78 per year.

## Theorem (continuous compounding is the limit of frequent compounding)

$P\left(1+\frac{r}{n}\right)^{nt}\to Pe^{rt}$ as $n\to\infty$.
