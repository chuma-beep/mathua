# Modular checksums

A checksum appends a digit that makes a weighted sum vanish modulo a small number. The modulus catches single-digit errors and many transpositions.

## ISBN-10

The ten digits are weighted from ten down to one, and the total is zero modulo eleven. The final digit is chosen to satisfy that congruence.

## ISBN-13

The thirteen digits alternate weights one and three, and the total is zero modulo ten. The alternating weights catch adjacent transpositions.

## The Luhn check

The Luhn algorithm doubles every second digit from the right and subtracts nine when the result exceeds nine. The check digit makes the total zero modulo ten.

To check your understanding, weight the digits, alternate one and three and double alternate digits.

A checksum is a congruence, and its error-detection power comes from choosing weights that separate the errors it must catch.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (weighted checksums catch single-digit errors and adjacent swaps)

Take an ISBN-10 digit string $d_1d_2\ldots d_{10}$ with weights $10,9,\ldots,1$. Define
$S=\sum_{i=1}^{10}(11-i)d_i$. The code accepts exactly those strings with $S\equiv0\pmod{11}$, and the last digit is chosen to force this.

Such a code detects every single-digit error and every swap of two adjacent digits.

## Proof

A single-digit error replaces $d_j$ by $d_j'\ne d_j$ with $1\le d_j-d_j'\le9$ (or the negative), so $S$ changes by $(11-j)(d_j-d_j')$. Since $11$ is prime and $1\le 11-j\le10$, the factor $11-j$ is invertible mod $11$, and $d_j-d_j'\not\equiv0\pmod{11}$ because $|d_j-d_j'|\le9$. So the change is nonzero mod $11$ and a valid code is no longer valid.

A swap of adjacent digits $d_j,d_{j+1}$ changes $S$ by $(11-j)d_{j+1}+(10-j)d_j-\bigl((11-j)d_j+(10-j)d_{j+1}\bigr)=d_j-d_{j+1}$. Again $|d_j-d_{j+1}|\le9$, so the change is nonzero mod $11$ and the swap is caught.

## Worked example

Check the ISBN $0\text{-}306\text{-}40615\text{-}?$.

**Step 1.** Write the nine known digits and their weights:
$10\cdot0+9\cdot3+8\cdot0+7\cdot6+6\cdot4+5\cdot0+4\cdot6+3\cdot1+2\cdot5$.

**Step 2.** Sum them: $0+27+0+42+24+0+24+3+10=130$.

**Step 3.** Reduce mod $11$: $130=11\cdot11+9$, so $S\equiv9$.

**Step 4.** The check digit must satisfy $9+d\equiv0\pmod{11}$, so $d=2$.

**Answer.** The check digit is $2$, giving $0\text{-}306\text{-}40615\text{-}2$.

**Check.** $130+2=132=12\cdot11$, so $S\equiv0$, and the code validates.

### Common mistake

Treating the checksum as a parity count of digits. It is a weighted sum mod $11$, so a digit error is caught unless the weight times the difference is a multiple of $11$ — which cannot happen for a single-digit change. Dropping the weights (summing digits mod $10$) catches only about nine tenths of transpositions, which is exactly the Luhn failure mode.
