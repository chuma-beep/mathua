# Half-Life and Exponential Decay

## The Half-Life Model

Half-life is the time a decaying quantity needs to fall to half its initial size. If the half-life is h and the initial amount is A0, then after time t the amount is A0 times (1/2)^(t/h). The exponent counts how many half-lives have passed, which is why the model is exponential. After one half-life half remains, after two half-lives a quarter remains, and after three an eighth remains.

## Computing Remaining Amount

To compute a remaining amount, divide the elapsed time by the half-life, raise one half to that power and multiply by the initial amount. When the elapsed time is a whole number of half-lives the arithmetic is exact and no logarithm is needed. When it is not, the exponent is fractional and a calculator is appropriate. The same model describes radioactive decay, medicine clearing from the body and any process that loses a fixed fraction in each equal time interval.

## Solving for Time

Solving for time reverses the calculation. Set the model equal to the target amount, divide by the initial amount, and take a logarithm of both sides. Using base one half gives t = h log_(1/2)(A/A0), and using the natural logarithm gives t = h ln(A/A0) / ln(1/2). A negative elapsed time means the target is larger than the initial amount, which is outside the decay story. Comparing two materials means comparing their half-lives, not their starting amounts, because the starting amount only scales the curve.

## Theorem (half-life gives the decay constant)

A quantity with half-life $h$ satisfies $N(t)=N_0\left(\tfrac12\right)^{t/h}=N_0e^{-kt}$ with $k=\tfrac{\ln2}{h}$.

## Proof

After each interval of length $h$ the amount halves, so after $m$ intervals it is $N_0(1/2)^m$; writing $m=t/h$ gives the first form. Setting the two forms equal at $t=h$ gives $\tfrac12=e^{-kh}$, hence $k=\ln2/h$.

## Worked example

**Step 1.** Carbon-14 has $h=5730$ years and a sample has $N/N_0=0.6$.
**Step 2.** $0.6=0.5^{t/5730}$, so $t=5730\ln0.6/\ln0.5$.
**Step 3.** $\ln0.6=-0.5108$, $\ln0.5=-0.6931$, ratio $0.7370$, so $t=4223$ years.

**Answer.** about 4223 years old.

**Check.** $0.5^{4223/5730}=0.5^{0.7370}=0.6000$, matching the measured fraction.

### Common mistake

using $k=h\ln2$ or forgetting the logarithm base in the exponent.
