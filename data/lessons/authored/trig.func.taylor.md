# Taylor series of sine and cosine

The Taylor series of sine and cosine around zero are power series whose coefficients come from the four-step derivative cycle.

## The sine series

Only odd powers survive, because every even derivative of sine vanishes at zero. The series is
\(\sin x = x - x^{3}/6 + x^{5}/120 - x^{7}/5040 + \cdots\). At \(x = 1\) the first four terms give
\(1 - 0.16667 + 0.00833 - 0.00020 = 0.84147\), which matches \(\sin 1\) to five decimal places.
Four terms already reach that accuracy, because the factorial in each denominator grows quickly.

## The cosine series

Cosine keeps the even powers and starts at 1. The series is
\(\cos x = 1 - x^{2}/2 + x^{4}/24 - x^{6}/720 + \cdots\). At \(x = 1\) the first four terms give
\(1 - 0.5 + 0.04167 - 0.00139 = 0.54028\), while \(\cos 1 = 0.54030\). The two agree to three
decimal places; the gap is the size of the next term.

## Reading a coefficient

A coefficient is read straight from the factorial pattern. In the sine series the term in
\(x^{5}\) has coefficient \(1/120\), while the term in \(x^{6}\) is absent, so its coefficient is
zero. In the cosine series the term in \(x^{6}\) has coefficient \(-1/720 \approx -0.00139\). In
both series the coefficient of \(x^{n}\) is the value of the \(n\) th derivative at zero divided
by \(n!\). Neither series needs any restriction on \(x\).

The factorial in the denominator is what makes both series converge everywhere.

## Theorem (Taylor series of sine and cosine)

$\sin x = \sum_{k\ge0}\frac{(-1)^k x^{2k+1}}{(2k+1)!}$ and $\cos x = \sum_{k\ge0}\frac{(-1)^k x^{2k}}{(2k)!}$ for all real $x$, with remainders bounded by the next term in absolute value.

## Proof

The derivatives of sine cycle through four values, so the Taylor coefficients at $0$ are $1, 0, -1, 0$ repeating, giving the odd series; the cosine series follows the same way with the even coefficients. Convergence everywhere follows from the ratio test, since factorials outgrow powers. The Lagrange remainder is bounded by the next term because all derivatives are bounded by $1$.

## Worked example

Approximate $\sin(0.5)$ by three terms and bound the error.

**Step 1.** $\sin(0.5) \approx 0.5 - 0.5^3/6 + 0.5^5/120 = 0.5 - 0.020833 + 0.000260 = 0.479427$.

**Step 2.** The next term is $0.5^7/5040 \approx 1.55\times10^{-6}$.

**Step 3.** The true value is $0.4794255\ldots$

**Answer.** The error is about $1.5\times10^{-6}$, matching the bound.

**Check.** The alternating series has decreasing terms, so the error is bounded by the first omitted term, as observed.

### Counterexample

Truncating the series far from the origin needs many terms, and a fixed number of terms is not uniformly accurate. At $x = 10$ the terms of the sine series grow before shrinking, and the partial sums oscillate wildly; the series still converges, but slowly in the sense that cancellation of large terms loses precision. The bound is in terms of the next term, which is huge for moderate truncation.
