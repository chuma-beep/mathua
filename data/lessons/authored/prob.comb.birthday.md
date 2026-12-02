# The birthday problem

The birthday problem asks how many people are needed before two share a birthday is more likely than not.

## Complement

No shared birthday means all birthdays are distinct, which has probability \(n!/(n^k)\) for \(k\) people out of \(n\) days.

## Threshold

The threshold grows like the square root of the number of days, about 23 for 365 days.

## Pairs

The expected number of shared pairs is the number of pairs divided by the number of days.

To check your understanding, count ordered birthdays, solve for half and count the pairs.

Collisions appear at the square-root scale.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Birthday threshold)

Let \(n\) be the number of days and let \(k\) people have independent uniform
birthdays. Then
\[
\Pr(\text{all distinct}) = \prod_{i=0}^{k-1}\left(1-\frac{i}{n}\right)
\le \exp\left(-\frac{k(k-1)}{2n}\right).
\]
The smallest \(k\) for which a shared birthday is more likely than not is therefore
about \(\sqrt{2\ln 2}\,\sqrt n \approx 1.1774\sqrt n\).

## Proof

Condition on the first \(i\) birthdays being distinct. The next person avoids all
of them with probability \(1-i/n\), so multiplying gives the product. Use
\(1-x\le e^{-x}\) term by term:
\[
\prod_{i=0}^{k-1}\left(1-\frac{i}{n}\right)
\le \prod_{i=0}^{k-1} e^{-i/n}
= \exp\left(-\frac{1}{n}\sum_{i=0}^{k-1} i\right)
= \exp\left(-\frac{k(k-1)}{2n}\right).
\]
Set the exponent equal to \(\ln 2\). Then \(k(k-1)=2n\ln 2\), and for large \(n\)
the linear term in \(k\) is negligible, so \(k\approx\sqrt{2\ln 2}\sqrt n\).

## Worked example

Take \(n=365\) days and \(k=23\) people. The exponent is
\[
\frac{k(k-1)}{2n} = \frac{23\cdot 22}{2\cdot 365} = \frac{253}{365} = 0.69315,
\]
which is \(\ln 2\) to five places. The bound gives
\(\Pr(\text{all distinct})\le e^{-\ln 2}=0.5\), so 23 people give at least even odds
of a shared birthday.

**Answer.** \(\Pr(\text{shared})\ge 0.5\). The exact product is \(0.4927\), so the true
probability is \(1-0.4927=0.5073\), just over one half.

**Check.** \(23\cdot 22 = 506\), \(506/730 = 0.69315\), and \(e^{-0.69315}=0.5000\). The
exact value \(0.4927\) comes from \(365\cdot 364\cdots 343/365^{23}\).

### Common mistake

The birthday problem does not say that 23 people give even odds that someone
shares *your* birthday. That is a different event: with one fixed day the chance is
\(1-(364/365)^{22}=0.0586\), and 253 people are needed for even odds. The birthday
problem counts every pair, and 23 people contain \(\binom{23}{2}=253\) pairs.
