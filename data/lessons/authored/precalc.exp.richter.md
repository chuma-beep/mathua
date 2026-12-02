# The Richter scale

The Richter magnitude of an earthquake is a logarithm of the amplitude recorded by a seismograph. One unit of magnitude multiplies the amplitude by ten.

## The definition

Magnitude is the base-ten logarithm of the ratio of amplitude to a reference amplitude, so equal differences in magnitude are equal ratios of amplitude.

## Comparing events

Two events differing by m magnitudes differ in amplitude by a factor of ten to the m.

## Energy

Energy grows faster than amplitude. A modest magnitude difference corresponds to a much larger energy ratio, which is why the scale is compressed.

To check your understanding, take the ratio, subtract magnitudes and compare magnitudes.

A logarithmic scale reports ratios, never absolute sizes.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a magnitude step multiplies amplitude by ten and energy by about 31.6)

With $M=\log_{10}(A/A_0)$, an increase $\Delta M$ multiplies amplitude by $10^{\Delta M}$. Since radiated energy scales as $A^{3/2}$, it is multiplied by $10^{1.5\Delta M}$: one magnitude is a factor $10^{1.5}=31.62$ in energy, and two magnitudes is $10^{3}=1000$.

## Proof

$M+\Delta M=\log_{10}(A'/A_0)$ and $M=\log_{10}(A/A_0)$ give $\Delta M=\log_{10}(A'/A)$, hence $A'=A\cdot10^{\Delta M}$. Energy proportional to $A^{3/2}$ gives $E'/E=(A'/A)^{3/2}=10^{1.5\Delta M}$.

## Worked example

An event of magnitude 6.0 and one of 7.0.

**Step 1.** Amplitude ratio $10^{1}=10$.

**Step 2.** Energy ratio $10^{1.5}=31.62$.

**Step 3.** A magnitude 4.0 event against 6.0: $\Delta M=2$, amplitude ratio $100$, energy ratio $10^{3}=1000$.

**Answer.** One magnitude is 10 times the amplitude and 31.6 times the energy.

**Check.** $\log_{10}31.62=1.5$, and $1.5/1=1.5$, the exponent ratio used.

### Common mistake

Treating magnitude as proportional to energy, so that a two-step rise is called a factor of two. It is a factor of a thousand.

## Theorem (the scale is defined up to its reference)

Changing the reference amplitude $A_0$ to $cA_0$ shifts every magnitude by the constant $-\log_{10}c$ and leaves all differences unchanged.
