# Compound interest

## The yearly factor

Interest compounded once a year multiplies a balance by \(1 + r\) each year, where \(r\) is the rate as a decimal. A rate of 25% is a factor of 1.25, and a rate of 50% is 1.5.

So the balance after \(t\) years is \(P(1+r)^t\), which is the exponential model with a base greater than 1 and the number of years as the exponent.

## Repeated multiplication

The compounding is repeated multiplication, which is why the growth accelerates: an investment of 500 at 25% is 625 after one year, 781.25 after two, and 976.5625 after three, and the yearly gain itself grows.

More frequent compounding uses the same idea with more periods of smaller size, and the limit as the periods shorten is where the number \(e\) appears.

## Why it beats simple interest

Simple interest adds the same amount every year, so the balance grows linearly: \(P(1 + rt)\). Compound interest multiplies, so the balance grows exponentially, and the difference is small at first and enormous later, which is the same distinction that separates an exponential model from a linear one.

## Theorem (compound and continuous interest)

An amount $P$ at nominal annual rate $r$, compounded $n$ times a year for $t$ years, grows to $A=P\left(1+\frac rn\right)^{nt}$. As $n\to\infty$ the balance tends to $Pe^{rt}$.

## Proof

After each of the $nt$ compounding periods the balance is multiplied by $1+r/n$, so $A=P(1+r/n)^{nt}$ by induction on the number of periods. For the limit, write $\left(1+\frac rn\right)^{n}=e^{n\ln(1+r/n)}$ and use $\ln(1+u)=u-\frac{u^2}{2}+O(u^3)$ with $u=r/n$: then $n\ln(1+r/n)=r-\frac{r^2}{2n}+O(n^{-2})\to r$. Hence $\left(1+\frac rn\right)^{nt}\to e^{rt}$.

## Worked example

Invest 1000 at 5% for 10 years, monthly and then continuously.

**Step 1.** Monthly: $n=12$, $nt=120$, $A=1000\left(1+\frac{0.05}{12}\right)^{120}$.

**Step 2.** The factor is $1.0041667^{120}$. Using $\ln$: $120\ln 1.0041667=120(0.0041580)=0.49896$.

**Step 3.** $e^{0.49896}=1.64701$, so $A=1647.01$.

**Step 4.** Continuous: $1000e^{0.05\cdot10}=1000e^{0.5}=1648.72$.

**Answer.** 1647.01 monthly, 1648.72 continuously; the gap is the remaining compounding.

**Check.** More frequent compounding always adds a little: the continuous value is the supremum, and $1648.72>1647.01$.

### Common mistake

Multiplying the rate by the number of years and compounding once, $P(1+rt)=1000(1.5)=1500$. That is simple interest, which omits interest on interest.
