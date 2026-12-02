# Order Statistics

**Order statistics:** For observations $X_1, \dots, X_n$, the sorted values $X_{(1)} \le \cdots \le X_{(n)}$ are the order statistics. The maximum is $X_{(n)}$ and the minimum is $X_{(1)}$.

## Sorting the sample

Order statistics record the positions of the observations rather than their labels. The maximum and minimum are the most-used members, and their distributions are simple for independent observations. The indicator that the maximum is at most a threshold becomes the intersection of the indicators that every observation is at most that threshold, which is where the product structure comes from.

## Worked: the maximum of uniforms

If the observations are independent and uniform on the unit interval, then the maximum is at most $x$ exactly when all of them are, so its distribution function is $x^n$. For three observations the probability that the maximum is at most one half is $(1/2)^3 = 0.125$. The maximum is driven toward one as the sample grows, because it must exceed every observation.

## The minimum and the density

The minimum exceeds a threshold exactly when every observation does, so its distribution function is $(1 - x)^n$ on the unit interval. Differentiating an order statistic's distribution function gives its density, which for the maximum is $n x^{n-1}$. These formulas are the basis of tests and estimators that rely on extremes rather than on averages.

## Theorem (the distribution of the maximum)

For independent variables with common distribution $F$, the maximum $M_n$ has $P(M_n\le x)=F(x)^n$ and the minimum has $P(m_n\le x)=1-(1-F(x))^n$; the $k$-th order statistic has density $\frac{n!}{(k-1)!(n-k)!}f(x)F(x)^{k-1}(1-F(x))^{n-k}$.

## Proof

The maximum is at most $x$ exactly when every variable is, and independence multiplies the probabilities. The minimum exceeds $x$ exactly when all do, so $P(m_n>x)=(1-F(x))^n$. For the $k$-th order statistic, choose which variable occupies rank $k$ and count the arrangements of the others below and above, giving the multinomial coefficient and the three factors.

## Worked example

Three independent uniforms on $(0,1)$ are drawn. Find $P(\max>0.8)$ and $E[\max]$.

**Step 1.** $P(\max\le0.8)=0.8^3=0.512$.

**Step 2.** $P(\max>0.8)=0.488$.

**Step 3.** $E[\max]=\int_0^1P(\max>t)dt=\int_0^1(1-t^3)dt=1-0.25=0.75$.

**Answer.** $P(\max>0.8)=0.488$ and $E[\max]=0.75$.

**Check.** The general formula gives $E[\max]=n/(n+1)=3/4$ for $n=3$, agreeing with the integral.

### Common mistake

using $F(x)^n$ for the minimum. The minimum needs $1-(1-F)^n$, which for the uniforms at $x=0.2$ gives $0.488$, not $0.008$.
