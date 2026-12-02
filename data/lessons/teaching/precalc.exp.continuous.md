# Continuous Compounding

**Continuous compounding:** At nominal annual rate $r$, a principal $P$ grows to $A = P e^{rt}$ after $t$ years. It is the limit of $P(1+r/n)^{nt}$ as the number of compounding periods $n$ grows without bound.

## The limit of more frequent compounding

Compounding more often raises the effective rate, but the increases shrink: monthly is slightly better than quarterly, daily slightly better than monthly, and the sequence converges. The limit is the exponential $e^{rt}$, where $e$ is the base that makes the growth rate exactly $r$ at every instant.

## Worked: doubling with continuous compounding

1. Start with $P = 1000$ and $r = 0.05$.
2. The amount is $A(t) = 1000 e^{0.05t}$.
3. At $t = 0$ the amount is 1000; at $t = 10$ it is $1000 e^{0.5} \approx 1648.72$.

## Why e appears

The limit $\lim_{n\to\infty}(1+r/n)^n = e^r$ is the definition of the exponential in disguise. For the same nominal rate, continuous compounding gives the largest amount, so annual compounding is a lower bound and continuous compounding is the upper bound. In practice the difference is small for modest rates, but it is the clean formula for growth at every instant.

## Theorem (continuous compounding)

A principal $P$ at nominal annual rate $r$ compounded continuously grows to $A(t)=Pe^{rt}$, and the effective annual rate is $e^{r}-1$.

## Proof

The balance after $n$ periods per year is $P(1+r/n)^{nt}$. Taking logarithms, $nt\ln(1+r/n)\to rt$ because $\ln(1+u)/u\to1$ with $u=r/n$. Exponentiating gives $Pe^{rt}$, and setting $t=1$, $P=1$ gives the effective rate.

## Worked example

$P=500$, $r=0.04$, $t=7$.

**Step 1.** $rt=0.28$.

**Step 2.** $e^{0.28}=1.323130$.

**Step 3.** $A=500\cdot1.323130=661.56$.

**Answer.** 661.56 after seven years; effective rate $e^{0.04}-1=4.0811$ percent.

**Check.** Annual compounding gives $500(1.04)^{7}=657.97$, smaller, as the limit must be the largest of the compounding schemes.

### Common mistake

Using $(1+r)^{t}$ for continuous growth; that is annual compounding, and it understates the balance by 3.59 here.

## Theorem (continuous growth has constant relative rate)

If $A=Pe^{rt}$ then $A'/A=r$ at every time, so the doubling time is $\ln2/r$ regardless of $P$.
