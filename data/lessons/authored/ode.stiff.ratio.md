# The stiffness ratio

A stiff system contains rates that differ by orders of magnitude. The stiffness ratio measures that spread, and it decides how much a step is limited by stability rather than by accuracy.

## The definition

The ratio is the largest magnitude eigenvalue divided by the smallest. Equivalently it is the longest time scale divided by the shortest, so a large ratio means the solution has both slow and fast behaviour.

## Why explicit methods suffer

An explicit method is stable only when the step times the largest eigenvalue lies in a bounded region. The step is then tied to the fast mode even after that mode has decayed and only the slow mode remains.

## The symptom

An explicit solver takes far more steps than the accuracy of the answer requires. The step is chosen by stability, and reducing the tolerance changes nothing until the stability limit is reached.

To check your understanding, identify the extreme eigenvalues, write the stability bound and observe the step count.

Stiffness is a property of the spectrum rather than of the solution, and the ratio is the number that predicts the wasted work.

## Theorem (the stiffness ratio is the cost penalty)

For a linear system $y'=Ay$ with eigenvalues $\lambda_1,\dots,\lambda_n$ having negative real parts, the stiffness ratio is
$$R=\frac{\max_i|\mathrm{Re}\,\lambda_i|}{\min_i|\mathrm{Re}\,\lambda_i|}.$$
Explicit methods are stable only when $h\le C/\max|\lambda_i|$, while accuracy demands $h\approx 1/\min|\lambda_i|$; hence an explicit solver needs about $R$ times more steps than accuracy alone would require.

## Proof

The stability region of explicit Euler is $|1+h\lambda|\le1$, which for real negative $\lambda$ means $h\le2/|\lambda|$; the same argument applies to every mode, so the binding restriction comes from the largest magnitude. The local error of a $p$th-order method is $O(h^{p+1}y^{(p+1)})$, and $y^{(p+1)}$ contains factors of the slow eigenvalues, so resolving the slow mode to a fixed relative tolerance fixes $h\sim1/\min|\lambda|$ up to a constant. The ratio of the two step sizes is therefore of order $R$.

## Worked example

Take $y_1'=-1000y_1$, $y_2'=-y_2$ with $y_1(0)=y_2(0)=1$.

**Step 1.** $\lambda_1=-1000$, $\lambda_2=-1$, so $R=1000$.

**Step 2.** Explicit Euler stability needs $h\le2/1000=0.002$.

**Step 3.** Resolving $e^{-t}$ to $1\%$ needs $h\approx0.01$, which the stability limit forbids.

**Step 4.** Over $t\in[0,1000]$, the stable step forces $5\times10^5$ steps instead of $10^5$.

**Answer.** $R=1000$; stability, not accuracy, sets the step.

**Check.** With $h=0.003$ the mode $y_1$ obeys $1+h\lambda_1=-2$, magnitude $2>1$, so it doubles in magnitude each step and the computation diverges.

### Common mistake

Reading $R$ as a property of the solution's behaviour. The fast mode decays within $0.001$ and then contributes nothing; the ratio measures the numerical penalty, not the physics.
