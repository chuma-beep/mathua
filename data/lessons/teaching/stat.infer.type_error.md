# Type I and II Errors and Power

**Two errors:** A Type I error rejects a true null (a false alarm, rate $\alpha$); a Type II error fails to reject a false null (a missed detection, rate $\beta$). Power is $1 - \beta$, the chance of detecting a real effect.

## Two ways to be wrong

The four outcomes form a table: a true null is either kept correctly or rejected wrongly, and a false null is either detected or missed. Lowering alpha shrinks the false-alarm region, but with a fixed sample it also enlarges the missed-detection region, because the rejection threshold moves.

## Worked: the trade in one table

1. Test at alpha = 0.05: 5 percent of true nulls are rejected, and a real effect is detected with whatever power the design provides.
2. Tighten to alpha = 0.01: false alarms fall to 1 percent, but the critical value moves outward and power drops.
3. Increase the sample size: the standard error shrinks, so power rises without raising alpha.

## Power and sample size

Power depends on the effect size, the variance, the sample size and alpha. The usual way to raise it is to collect more data, which shrinks the standard error and separates the true effect from noise. Power is worth computing before an experiment: an underpowered study can miss a real effect and still look perfectly valid.

## Derivation

Consider a one-sided test of $H_0: \mu = \mu_0$ against $H_1: \mu = \mu_1 > \mu_0$, with known $\sigma$ and sample size $n$. Reject when

$$Z = \frac{\bar{X} - \mu_0}{\sigma/\sqrt{n}} > z_{1-\alpha}.$$

Under the alternative the same statistic is shifted:

$$Z \sim N\left(d, 1\right), \qquad d = \frac{\mu_1 - \mu_0}{\sigma/\sqrt{n}}.$$

The power is therefore

$$\Pi = P(Z > z_{1-\alpha}) = 1 - \Phi(z_{1-\alpha} - d) = \Phi(d - z_{1-\alpha}),$$

and the Type II error rate is $\beta = \Phi(z_{1-\alpha} - d)$. Both follow from one standard normal curve: $\alpha$ is the area beyond the threshold under the null, and $\beta$ is the area below it under the alternative.

Solving $\Phi(d - z_{1-\alpha}) = 1 - \beta$ gives $d = z_{1-\alpha} + z_{1-\beta}$, hence

$$n = \left(\frac{(z_{1-\alpha} + z_{1-\beta})\,\sigma}{\mu_1 - \mu_0}\right)^2.$$

Three facts follow. Power rises with the standardised effect $d$, so a tiny effect needs a large sample. Lowering $\alpha$ raises the threshold and lowers power at fixed $n$. And for a two-sided test the threshold is $z_{1-\alpha/2}$, which is why two-sided tests need slightly larger samples for the same power.
