# Annuities

An annuity is a sequence of equal payments made at regular intervals. Its future value is a geometric series whose ratio is the periodic growth factor.

## Future value

Each payment accumulates interest for a different number of periods, so the future value is the payment times a geometric sum.

## The sum

The geometric sum of the accumulation factors simplifies to a single fraction involving the growth factor and the number of payments.

## Present value

Discounting every payment to the start gives the present value, which is the future value divided by the growth factor raised to the number of periods.

To check your understanding, accumulate each payment, use the geometric sum and discount each payment.

Draw the payment timeline, because the number of interest periods per payment is the usual source of error.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (present value of an annuity)

Payments $R$ at the end of each of $n$ periods, with interest rate $i$ per period, have present value
$$ PV=R\,\frac{1-(1+i)^{-n}}{i}. $$

## Proof

Discount each payment separately: the $k$-th payment is worth $R(1+i)^{-k}$ today, so $PV=R\sum_{k=1}^{n}(1+i)^{-k}$, a geometric series with ratio $(1+i)^{-1}$. Summing gives $R\dfrac{(1+i)^{-1}\left(1-(1+i)^{-n}\right)}{1-(1+i)^{-1}}=R\dfrac{1-(1+i)^{-n}}{i}$ after multiplying numerator and denominator by $(1+i)$.

## Worked example

Find the present value of \$500 paid monthly for 5 years at 6\% annual interest compounded monthly.

**Step 1.** $i=\dfrac{0.06}{12}=0.005$ and $n=5\cdot12=60$.

**Step 2.** $(1.005)^{60}=1.348850$, so $(1.005)^{-60}=0.741372$.

**Step 3.** $1-0.741372=0.258628$; divide by $0.005$: $51.7256$.

**Step 4.** Multiply by $R=500$: $PV\approx25{,}862.80$.

**Answer.** About \$25,862.80.

**Check.** Total paid is $500\cdot60=30{,}000$, and the present value is lower because of discounting; the ratio $25{,}862.80/30{,}000\approx0.862$ matches an average discount of roughly 14\%.

### Common mistake

Using the annual rate in place of the monthly rate, or counting $n=5$ periods instead of $60$. The rate and the count must share the same period.
