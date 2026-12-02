# Sums of three squares

Legendre's three-square theorem decides exactly which integers are sums of three squares. The obstruction is a single residue pattern modulo eight.

## The theorem

An integer is a sum of three squares unless it has the form four to the a times a number congruent to seven modulo eight. The power of four can be divided out.

## The obstruction

Numbers congruent to seven modulo eight cannot be written as three squares. Reducing modulo eight shows that three squares never sum to seven.

## Descent

If a number is a sum of three squares and divisible by four, all three squares are even. Dividing by four preserves representability, which is why the power of four is irrelevant.

To check your understanding, state the excluded form, reduce modulo eight and assume divisibility by four.

Three squares fail on one residue class modulo eight, and the failure survives multiplication by powers of four.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Legendre's three-square theorem)

A positive integer $n$ is a sum of three integer squares if and only if $n\ne 4^a(8b+7)$ for integers $a,b\ge0$.

## Proof

One direction is a mod-8 computation: every square is $0,1$ or $4$ modulo 8, so a sum of three squares cannot be $7$ modulo 8; multiplying by $4$ preserves the obstruction because $4\cdot7\equiv 4\pmod 8$ and dividing a representation by $4$ when all three squares are even shows the obstruction is inherited from $4^a$.

The converse is Gauss's theorem (equivalently the three-squares theorem proved through ternary quadratic forms): if $n$ is not of that shape then the form $x^2+y^2+z^2$ represents it, because the local conditions at every prime are then satisfied and the Hasse–Minkowski principle applies to this form.

## Worked example

$22=9+9+4=3^2+3^2+2^2$, and $22=8\cdot2+6$ is not $7\pmod 8$, so it is representable. Now $23=8\cdot2+7\equiv7\pmod 8$; trying all squares up to 23 — $0,1,4,9,16$ — no three of them sum to 23: $9+9+4=22$, $16+4+1=21$, $16+4+4=24$, $9+9+9=27$. So 23 is not representable, as the theorem says. Finally $28=4\cdot7$: dividing by 4 would give $7$, itself of the forbidden shape, and indeed no three squares give 28.

**Check.** $3^2+3^2+2^2=9+9+4=22$ exactly, and 23 is excluded by its residue, not by a failed search.

### Common mistake

Testing residues modulo 4 instead of modulo 8 after stripping factors of 4. The forbidden shape is $4^a(8b+7)$, so one must divide out the full power of 4 first; $28$ looks harmless modulo 8 but reduces to the forbidden 7.
