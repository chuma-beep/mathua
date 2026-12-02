# Fitting an exponential model

An exponential model is fitted from two data points by solving for the growth factor and then for the initial value. The ratio of two outputs gives the factor directly.

## The ratio

Dividing the later output by the earlier one cancels the initial value and leaves the growth factor raised to the elapsed time.

## The growth factor

Take the appropriate root to recover the factor for one time unit. A factor above one means growth and a factor below one means decay.

## The initial value

Substitute one data point back into the model to solve for the initial value.

To check your understanding, divide the outputs, take the root and substitute a point.

Two points determine two parameters, which is exactly the number in the model.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (an exponential model is determined by two points)

Suppose $N(t)=N_0e^{kt}$ with $N_0>0$ and $N(t_1)=N_1>0$, $N(t_2)=N_2>0$ for $t_2\ne t_1$. Then
$$k=\frac{\ln(N_2/N_1)}{t_2-t_1},\qquad N_0=N_1e^{-kt_1},$$
and no other pair $(N_0,k)$ fits both points.

## Proof

Dividing the two equations gives $N_2/N_1=e^{k(t_2-t_1)}$. Both sides are positive, so taking logarithms is legitimate and yields $k(t_2-t_1)=\ln(N_2/N_1)$; since $t_2\ne t_1$ this determines $k$. Substituting back gives $N_0=N_1e^{-kt_1}$, and $N_0>0$ because $N_1>0$. If $(N_0',k')$ also fit, the same two steps give $k'=k$ and then $N_0'=N_0$.

## Worked example

A culture has 100 cells at $t=2$ hours and 400 at $t=5$ hours.

**Step 1.** Ratio $N_2/N_1=4$, so $k=\ln 4/3=1.386294/3=0.462098$.

**Step 2.** $N_0=100e^{-0.462098\cdot2}=100e^{-0.924196}=39.70$.

**Step 3.** Doubling time $\ln 2/k=0.693147/0.462098=1.500$ hours.

**Answer.** $N(t)=39.70e^{0.4621t}$, doubling every 1.5 hours.

**Check.** $N(5)=39.70e^{2.31049}=39.70\cdot10.079=400.1$, and $N(2)=39.70\cdot2.520=100.0$. Both points are recovered.

### Common mistake

Fitting a straight line to $(t,N)$ and then exponentiating the result. A line through the two points would put $N(3.5)=250$; the exponential gives $39.70e^{1.617}=199.4$. Only $\ln N$ is linear in $t$.

## Theorem (the logarithmic scale compares ratios, not differences)

On a base-$10$ logarithmic axis the distance between marks $a$ and $b$ measures $\log_{10}(b/a)$: one decade per factor of ten. The geometric midpoint of the interval has value $\sqrt{ab}$.
