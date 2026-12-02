# Logarithmic scales and orders of magnitude

A logarithmic scale reports how many powers of ten separate two values. Equal distances on the scale mean equal multiplicative factors.

## Orders of magnitude

One order of magnitude is a factor of 10. A value \(10^k\) times another differs by \(k\) orders of magnitude.

Orders of magnitude compare size, not difference. Going from 100 to 1000 is one order, while going from 100 to 200 is less than one.

## Decades and factors

A decade is a factor of 10, so \(k\) decades is a factor of \(10^k\). Two decades is a factor of 100.

The same idea appears in pH, decibels and Richter magnitude, where a fixed change on the scale multiplies the underlying quantity.

## Reading a logarithm

\(\log_{10}(N)\) is the exponent \(k\) such that \(10^k=N\). So \(\log_{10}(1000)=3\).

A logarithm of a number between 1 and 10 lies between 0 and 1. Negative logarithms describe values below 1.

A factor of 1000 is three decades, and a factor of 0.01 is two decades downward. The sign of the exponent records the direction.

## Theorem (logarithmic scales turn ratios into differences)

On a logarithmic scale, equal distances represent equal ratios; a change of one decade multiplies the quantity by 10 and adds 1 to $\log_{10}$, which is why the Richter and decibel scales are logarithmic.

## Proof

The distance between $x_1$ and $x_2$ on the scale is proportional to $\log x_2-\log x_1=\log(x_2/x_1)$, which depends only on the ratio. Hence a fixed distance corresponds to a fixed multiplicative factor, not a fixed additive increment.

## Worked example

**Step 1.** An earthquake of magnitude 6 releases $10^{1.5}$ times the energy of one of magnitude 5... using $E\propto10^{1.5M}$, the ratio is $10^{1.5}=31.62$.
**Step 2.** A 3-decibel increase multiplies power by $10^{0.3}=1.995$.
**Step 3.** Ten decibels is a factor of 10.

**Answer.** magnitude +1 is about 31.6 times the energy; +10 dB is 10 times the power.

**Check.** $10^{1.5}=31.62$ and $10^{1}=10$, both from the ratio formula.

### Common mistake

reading a logarithmic scale as linear, so that a step of 1 is mistaken for adding a constant amount.
