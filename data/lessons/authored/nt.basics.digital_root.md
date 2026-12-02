# Digital roots and casting out nines

A digital root is the single digit left after repeatedly summing digits. It is the least positive residue modulo 9, which makes it a fast arithmetic check.

## Digit sums

Add the digits of a positive integer and repeat until one digit remains. The result is between 1 and 9. For a multiple of 9 the process ends at 9 rather than at 0.

## Casting out nines

Because 10 is congruent to 1 modulo 9, every decimal digit contributes its face value modulo 9. The digital root is therefore the least positive residue of the whole number modulo 9. This gives a quick check on a long sum.

## Sums and products

The digital root of a sum is the digital root of the sum of the digital roots. The same holds for a product. These rules let a learner check an arithmetic result without recomputing it.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (digital root is reduction modulo 9)

For $n\ge1$ the repeated digit sum ends at $1+((n-1)\bmod 9)$, which equals the class of $n$ modulo 9 written with 9 in place of 0.

## Proof

Since $10\equiv1\pmod 9$, we have $10^k\equiv1$, so a number with digits $d_k$ satisfies $n=\sum d_k10^k\equiv\sum d_k\pmod 9$. One pass of digit summing therefore preserves the class mod 9, and repeating it reaches a single digit in $1,\dots,9$. That digit is determined by the class, with 9 representing $0\bmod9$.

## Worked example

**Step 1.** $n=9876$, digits $9,8,7,6$.

**Step 2.** Sum: $9+8+7+6=30$.

**Step 3.** Sum again: $3+0=3$.

**Answer.** The digital root is 3.

**Check.** $9876=9\cdot1097+3$, so $9876\equiv3\pmod9$, matching. Also $1+((9876-1)\bmod9)=1+(9875\bmod9)=1+2=3$.

### Common mistake

Reporting 0 as a digital root. A positive number divisible by 9, such as 999, has digital root 9, because digits are in $1,\dots,9$.
