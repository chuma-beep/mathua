# Half-life

Half-life is the time a decaying quantity needs to fall to half its current size. The model is exponential with a base of one half per half-life.

## The model

After t time units the amount is the initial amount times one half raised to t over the half-life.

## Solving for time

Take a logarithm of both sides to bring the exponent down, then divide by the logarithm of one half.

## Remaining fraction

After n half-lives the remaining fraction is one over two to the n, which is the cleanest way to check an answer.

To check your understanding, write the base, take logarithms and count half-lives.

Half-life is a unit of time, so it never appears inside a logarithm without its time unit.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (half-life)

If a quantity decays as $N(t)=N_0\left(\tfrac12\right)^{t/T}$ where $T$ is the half-life, then equivalently $N(t)=N_0e^{-kt}$ with $k=\dfrac{\ln 2}{T}$. After $m$ half-lives the remaining fraction is $2^{-m}$.

## Proof

From $N(T)=\tfrac12N_0$ we get $e^{-kT}=\tfrac12$, so $kT=\ln2$ and $k=\ln2/T$. Substituting back, $e^{-kt}=e^{-(\ln2)t/T}=2^{-t/T}$. Setting $t=mT$ gives $2^{-m}$ by direct substitution.

## Worked example

Carbon-14 has a half-life of 5730 years. A sample retains 25% of its original carbon-14. Find its age.

**Step 1.** Write the fraction as a power of one half: $0.25=2^{-2}$.

**Step 2.** Match exponents in $2^{-t/5730}=2^{-2}$: $t/5730=2$.

**Step 3.** $t=11460$ years.

**Answer.** about 11,460 years.

**Check.** Two half-lives leave $\tfrac12\cdot\tfrac12=0.25$ of the original.

### Common mistake

Solving $0.25=1-kt$ and concluding $t=0.75T$. Decay is multiplicative, not a subtraction: 25% remaining is two halvings, not three quarters of one half-life.
