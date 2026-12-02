# Logarithmic Scales

**Logarithmic scale:** A scale that reports the logarithm of a ratio rather than the ratio itself. Equal steps mean equal multiplicative factors, so a large range of physical values compresses into a small range of numbers.

## Equal steps, multiplicative changes

On a base-10 log scale, one unit is a factor of 10, and two units are a factor of 100. This is why an earthquake of magnitude 6 releases far more energy than one of magnitude 4: the difference of 2 is two factors of 10 in amplitude.

## Worked: pH, Richter and decibels

1. pH is $-\log_{10}[H^+]$, so $[H^+] = 10^{-3}$ gives pH 3.
2. Richter magnitude is $\log_{10}(A/A_0)$, so an amplitude ratio of $10^4$ gives magnitude 4.
3. Sound level is $10\log_{10}(I/I_0)$ decibels, so an intensity ratio of $10^6$ gives 60 dB.

## Reading a scale backwards

To recover the physical quantity, invert the logarithm: $[H^+] = 10^{-\mathrm{pH}}$, $A/A_0 = 10^{M}$, and $I/I_0 = 10^{L/10}$. A change of 1 on the pH scale is a factor of 10 in concentration; a change of 10 dB is a factor of 10 in intensity. The scales are convenient precisely because the underlying quantities span many orders of magnitude.

## Theorem (the logarithmic axis measures ratios)

On an axis where the coordinate of a positive number $x$ is $\log_{10} x$, the distance between the marks for $a$ and $b$ is $\log_{10}(b/a)$: it depends only on the ratio, not on the size of the numbers. Consequently the mark halfway between $a$ and $b$ is the geometric mean $\sqrt{ab}$, not the arithmetic mean.

## Proof

Let $u=\log_{10} a$ and $v=\log_{10} b$. Then $v-u=\log_{10} b-\log_{10} a=\log_{10}(b/a)$, which involves $a$ and $b$ only through their ratio: doubling both numbers leaves every distance unchanged. The midpoint of the interval $[u,v]$ is $(u+v)/2=\log_{10}\sqrt{ab}$, because $10^{(u+v)/2}=\sqrt{10^{u}10^{v}}=\sqrt{ab}$. So the halfway mark is the geometric mean.

## Worked example

Place $3$ and $300$ on a base-$10$ log axis and find the distance between them and the halfway mark.

**Step 1.** Coordinates: $\log_{10} 3 \approx 0.4771$ and $\log_{10} 300 \approx 2.4771$.

**Step 2.** Distance: $2.4771-0.4771=2$, exactly two decades, consistent with $300/3=100=10^2$.

**Step 3.** Midpoint coordinate: $(0.4771+2.4771)/2=1.4771$, so the mark is $10^{1.4771}\approx 30$.

**Answer.** The marks are two decades apart and the halfway mark is $30$.

**Check.** $\sqrt{3\cdot 300}=\sqrt{900}=30$, and $30/3=10^1$ while $300/30=10^1$, so each half is one decade.

### Common mistake

Taking the arithmetic mean $151.5$ as the midpoint. That number is far to the right of centre: $\log_{10}151.5\approx 2.18$, which is $1.71$ decades above $3$ and only $0.29$ below $300$.
