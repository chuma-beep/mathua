# Mean time between failures

Mean time between failures is the expected operating time between consecutive failures of a repairable system.

## Constant hazard

For an exponential lifetime with rate \(\lambda\), the mean time between failures is \(1/\lambda\).

## Repair

With instantaneous repair the failure process is Poisson, so the mean inter-arrival time is the reciprocal rate.

## Distinction

Mean time to failure describes a non-repairable component, while mean time between failures describes a repaired one.

To check your understanding, take the rate, assume instantaneous repair and separate the two acronyms.

MTBF is a reciprocal rate under a constant hazard.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (MTBF and the long-run failure rate)

Consider a repairable system whose cycles consist of a working period with mean \(E[U]\) and a repair period with mean \(E[R]\), with independent identically distributed cycles. The long-run rate of failures is
\[
\frac{1}{E[U]+E[R]},
\]
so the mean time between failures is \(\mathrm{MTBF}=E[U]+E[R]\). When repair is instantaneous and the working period is exponential with rate \(\lambda\), this reduces to \(\mathrm{MTBF}=1/\lambda\).

## Proof

Let \(N(t)\) be the number of failures by time \(t\). The cycles form a renewal process with mean cycle length \(E[U]+E[R]=\mu_c\). The elementary renewal theorem gives
\[
\frac{N(t)}{t}\to\frac{1}{\mu_c}
\]
almost surely. That limit is the long-run failure rate, and its reciprocal is the mean time between failures. For instantaneous repair, \(E[R]=0\) and the cycle is the lifetime. An exponential lifetime with rate \(\lambda\) has mean \(1/\lambda\), so the failure rate is \(\lambda\) and \(\mathrm{MTBF}=1/\lambda\).

## Worked example

A repairable pump has mean uptime \(100\) hours and mean repair time \(4\) hours. Find the MTBF, the long-run failure rate and the availability.

The mean cycle length is
\[
\mathrm{MTBF}=100+4=104\ \text{hours}.
\]
The long-run failure rate is
\[
\frac{1}{104}\approx0.009615\ \text{failures per hour}.
\]
The availability is the fraction of time the pump works:
\[
A=\frac{100}{104}\approx0.9615.
\]

**Answer.** \(\mathrm{MTBF}=104\) hours, failure rate \(0.009615\) per hour (about \(84.2\) failures per year), availability \(0.9615\).

**Check.** Over \(10400\) hours the expected number of failures is \(10400/104=100\). The availability and the failure rate are different ratios: \(0.9615\) is uptime over total time, while \(0.009615\) is failures per hour. Multiplying the rate by the availability would mix the two.

### Common mistake

Mean time between failures is not the mean lifetime of a component. For a repairable system it includes the repair time, so it is the mean time to failure plus the mean time to repair. For a non-repairable component the corresponding quantity is the mean time to failure, with no repair term.
