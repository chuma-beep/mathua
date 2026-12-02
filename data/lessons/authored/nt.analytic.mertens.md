# Mertens theorems

Mertens theorems describe the average behaviour of the Möbius function. They say that cancellations are strong enough to keep the summatory function small.

## The summatory function

The Mertens function sums the Möbius function up to n. Its value records the imbalance between integers with an even and an odd number of prime factors.

## The square-root bound

Elementary estimates keep the Mertens function below the square root of n. The bound is not sharp, but it is enough for many arguments.

## Squarefree density

The Möbius function is nonzero exactly on squarefree integers. Their density is six over pi squared, so most integers contribute nothing to the sum.

To check your understanding, sum the Möbius values, state the bound and count squarefree integers.

Mertens theorems are statements about cancellation, and cancellation is what makes the Möbius function useful in analytic estimates.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Mertens' first theorem)

There is a constant $M\approx0.2615$ with
$$\sum_{p\le x}\frac1p=\log\log x+M+o(1).$$

## Proof

Write $1/p=\int_p^\infty t^{-2}\,dt$ and exchange sum and integral:
$$\sum_{p\le x}\frac1p=\sum_{p\le x}\frac1x+\int_2^x\frac{\pi(t)}{t^{2}}\,dt=\frac{\pi(x)}{x}+\int_2^x\frac{\pi(t)}{t^2}\,dt.$$
Substituting $\pi(t)\sim t/\log t$ gives $\int_2^x dt/(t\log t)=\log\log x-\log\log2$, so the sum grows like $\log\log x$; the constant collects the error terms, and evaluating at a finite $x$ gives the numerical value $M\approx0.2615$. The series $\sum1/p$ therefore diverges, but so slowly that its partial sums still grow like a double logarithm.

### Common mistake

Expecting $\sum1/p$ to converge because $\sum1/p^2$ does: the first power diverges, and only the double logarithm records how slowly.

## Worked example

**Step 1.** List the primes up to $100$ and their reciprocals' sum: the primes are $2,3,5,7,11,13,17,19,23,29,31,37,41,43,47,53,59,61,67,71,73,79,83,89,97$.

**Step 2.** Summing $1/p$ over them gives $0.5+0.3333+0.2+0.1429+0.0909+0.0769+0.0588+0.0526+0.0435+0.0345+0.0323+0.0270+0.0244+0.0233+0.0213+0.0189+0.0169+0.0164+0.0149+0.0141+0.0137+0.0127+0.0120+0.0112+0.0103=1.8028$.

**Step 3.** The prediction is $\log\log100+0.2615=\log 4.6052+0.2615=1.5272+0.2615=1.7887$.

**Answer.** The sum is $1.8028$, above the prediction by $0.0141$, which is the expected $o(1)$ error at this size.

**Check.** At $x=1000$ the sum grows to $2.1981$ while $\log\log1000+0.2615=1.9326+0.2615=2.1941$, so the gap narrows to $0.004$.
