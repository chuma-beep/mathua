# Amortisation

An amortised loan is repaid with equal payments whose present value equals the amount borrowed. Each payment covers the interest due and reduces the balance.

## The payment formula

The payment is the loan amount times the periodic rate divided by one minus the growth factor raised to the negative number of periods.

## Interest and principal

The interest part of a payment is the balance times the periodic rate. The remainder reduces the principal, so the split changes over the life of the loan.

## Remaining balance

The balance after a payment is the previous balance times the growth factor minus the payment.

To check your understanding, find the periodic rate, compute interest and apply the rate.

A larger payment shortens the loan superlinearly, because it also reduces future interest.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (amortising payment)

A loan $P$ at rate $i$ per period repaid in $n$ equal end-of-period payments requires
$$ R=\frac{P i}{1-(1+i)^{-n}}, $$
and the balance after $k$ payments is $B_k=P(1+i)^k-R\dfrac{(1+i)^k-1}{i}$.

## Proof

The present value of the payments must equal the loan: $P=R\dfrac{1-(1+i)^{-n}}{i}$ from the annuity theorem; solving for $R$ gives the formula. The balance recursion is $B_{k}=B_{k-1}(1+i)-R$ with $B_0=P$, whose solution is the stated closed form.

## Worked example

A \$20,000 loan at 6\% annual compounded monthly over 5 years.

**Step 1.** $i=0.005$, $n=60$, $(1.005)^{-60}=0.741372$.

**Step 2.** Denominator $1-0.741372=0.258628$.

**Step 3.** $R=\dfrac{20{,}000\cdot0.005}{0.258628}=\dfrac{100}{0.258628}\approx386.66$.

**Step 4.** First month: interest $100$, principal repaid $286.66$, balance $19{,}713.34$.

**Answer.** The monthly payment is about \$386.66.

**Check.** $386.66\cdot60=23{,}199.60$ total paid, so interest is about \$3,199.60; and $386.66\cdot51.7256\approx20{,}000$, recovering the loan.

### Common mistake

Dividing the loan by the number of payments ($20{,}000/60\approx333.33$), which ignores interest and cannot repay the loan.
