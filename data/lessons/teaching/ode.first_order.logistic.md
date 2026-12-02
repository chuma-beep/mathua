# The Logistic Equation

The logistic equation models a population that grows quickly at first and then slows as it approaches a limit set by its environment.

## The logistic model

The equation is

$$\frac{dP}{dt} = rP\left(1 - \frac{P}{K}\right),$$

where $P$ is the population, $r > 0$ is the intrinsic growth rate and $K > 0$ is the carrying capacity. When $P$ is small, the factor $1 - P/K$ is close to 1 and the population grows almost exponentially. As $P$ approaches $K$, the factor approaches 0 and growth slows.

## Carrying capacity and equilibria

Set the right-hand side equal to zero. The constant solutions are $P = 0$ and $P = K$. The zero solution is unstable: a small positive population moves away from it. The carrying capacity $K$ is stable, because populations below $K$ increase and populations above $K$ decrease.

## Maximum growth and long-run behavior

The growth rate is a downward parabola in $P$. Its maximum occurs halfway to the carrying capacity, at $P = K/2$. Substituting gives a maximum growth rate of $rK/4$. Every positive solution with $0 < P(0) < K$ increases and approaches $K$ as $t \to \infty$; every solution above $K$ decreases toward $K$.

## Theorem (the logistic solution)

The initial value problem $y'=ry(1-y/K)$, $y(0)=y_0$ with $r,K>0$ and $0<y_0<K$ has the unique solution
$$y(t)=\frac{K}{1+\bigl(\tfrac{K-y_0}{y_0}\bigr)e^{-rt}},$$
which increases to $K$; the equilibria are $y=0$ (unstable) and $y=K$ (stable).

## Proof

Separating, $\int \frac{dy}{y(K-y)}=\frac1K\int\Bigl(\frac1y+\frac1{K-y}\Bigr)dy=\frac1K\ln\frac{y}{K-y}=rt+C$. Hence $\frac{y}{K-y}=Ae^{rt}$ with $A=y_0/(K-y_0)$, and solving for $y$ gives the formula. Positivity and the sign of $y'=ry(1-y/K)$ show $y$ is increasing while below $K$ and bounded above, so it converges to $K$.

## Worked example

Take $r=1$, $K=10$, $y_0=1$.

**Step 1.** $\frac{K-y_0}{y_0}=9$, so $y=10/(1+9e^{-t})$.

**Step 2.** At $t=0$: $10/10=1$. At $t=\ln 9$: $10/(1+1)=5$, the halfway point.

**Step 3.** At $t=1$, $9e^{-1}=3.3106$, so $y=10/4.3106=2.320$.

**Answer.** $y(t)=10/(1+9e^{-t})$, reaching 2.320 at $t=1$ and approaching 10.

**Check.** $y'=90e^{-t}/(1+9e^{-t})^2$ and $ry(1-y/K)=y(1-y/10)$; at $t=1$, both equal $0.5397$.

### Common mistake

Using exponential growth $y_0e^{rt}$, which ignores the carrying capacity, or treating $K$ as a rate rather than the limiting population.
