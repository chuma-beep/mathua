# The remainder theorem

Dividing a polynomial by \(x-a\) looks like long division, but the remainder can be found with one substitution. The remainder theorem says the remainder is \(f(a)\), the value of the polynomial at the number that makes the divisor zero.

## Evaluate instead of divide

The divisor \(x-a\) is zero when \(x=a\). Substituting that value into the polynomial gives the remainder directly. For \(f(x)=x^3-2x+5\) divided by \(x-2\), the remainder is \(f(2)=8-4+5=9\).

This shortcut matters because long division is slow and easy to misalign. The theorem replaces a column of arithmetic with one evaluation. It works for any degree and any divisor of the form \(x-a\).

## Why the theorem works

Write the division as \(f(x)=(x-a)q(x)+r\), where \(q\) is the quotient and \(r\) is a constant remainder. The remainder has degree lower than the divisor, so for a linear divisor it is a number.

Set \(x=a\). The factor \(x-a\) becomes zero, the quotient term disappears, and \(f(a)=r\). The identity holds for every \(x\), so it must hold at this particular one. That is the whole proof.

## Remainders and roots

A remainder of zero means \(x-a\) divides the polynomial exactly, so \(a\) is a root. The remainder theorem therefore turns root testing into evaluation: if \(f(a)=0\), the factor belongs.

A nonzero remainder is also useful. It says how far the polynomial is from being divisible at that point. In practice, the theorem is the fastest way to check a suspected factor before committing to a full factorisation.

## Theorem (the remainder theorem)

Dividing $p$ by $x-r$ leaves remainder $p(r)$; dividing by $ax+b$ leaves remainder $p(-b/a)$.

## Proof

Write $p(x)=(x-r)q(x)+p(r)$ from the division algorithm with a constant remainder; substituting $x=r$ gives the claim. For $ax+b=a(x+b/a)$, the same argument at $x=-b/a$ gives $p(-b/a)$ scaled by the leading coefficient in the quotient, so the remainder is $p(-b/a)$.

## Worked example

**Step 1.** $p(x)=2x^3-3x^2+4x-5$, divisor $x-2$.
**Step 2.** $p(2)=16-12+8-5=7$.
**Step 3.** Synthetic division of coefficients $2,-3,4,-5$ by 2 gives $2,1,6,7$: quotient $2x^2+x+6$, remainder 7.

**Answer.** remainder 7.

**Check.** $(x-2)(2x^2+x+6)+7=2x^3-3x^2+4x-5$.

### Common mistake

reading the last synthetic entry as the value of the quotient.
