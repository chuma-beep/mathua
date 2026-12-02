# Sums of four cubes

Sums of four cubes represent many integers, but a modulo nine obstruction excludes two residue classes. The problem is a famous open case of Waring's problem.

## The obstruction

A cube is congruent to zero, one or minus one modulo nine. A sum of four cubes therefore cannot be congruent to four or five modulo nine.

## Small solutions

Many small integers have explicit four-cube representations. One is one cubed plus one cubed plus minus one cubed, and the pattern extends.

## The open problem

Whether every integer avoiding the obstruction is a sum of four cubes is open. The answer for three cubes was settled only recently.

To check your understanding, list cube residues, cube each term and state the conjecture.

Four cubes are blocked by a congruence modulo nine, and clearing that block is one of the remaining hard problems in additive number theory.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sums of cubes and the nine-cube example)

Every integer is a sum of nine non-negative cubes, and nine is necessary: $23$ cannot be written as a sum of eight non-negative cubes.

## Proof

$23=2\cdot8+7\cdot1=2^3+2^3+\underbrace{1+\cdots+1}_{7}$, nine cubes. To see eight cannot suffice: cubes are $0,1\pmod 9$ modulo 9 shifted by sign only for negative integers, so for non-negative cubes the sum of eight cube terms taken from $\{0,1,8,27,\dots\}$ that reaches 23 must use only $1$ and $8$ (since $27>23$). Write $23=8a+b$ with $a$ twos and $b$ ones, $a+b\le8$; then $a\le2$ because $3\cdot8=24>23$, and the cases give $23-8=15$ ($b=15$, too many), $23-16=7$ ($a=2$, $b=7$, total 9), so nine terms are needed.

The upper bound nine is Waring's theorem for $k=3$ with $g(3)=9$, proved by Hilbert's 1909 argument; the exact value $g(3)=9$ follows because $23$ and $239$ attain it.

## Worked example

$23=8+8+1+1+1+1+1+1+1$ uses exactly nine cubes. With integer cubes allowed the representation is shorter: $23=2^3+2^3+2^3+(-1)^3=8+8+8-1$. Compare $8=2^3$ (one cube), $9=2^3+1$ (two), $22=8+8+6\cdot1$ (eight), $23$ (nine).

**Check.** $2\cdot8+7\cdot1=23$ and $2+7=9$ terms; eight terms cannot reach 23 because the best is $2\cdot8+6\cdot1=22$.

### Common mistake

Assuming four cubes suffice because of Lagrange's four-square theorem. Squares and cubes behave differently: four squares always suffice, but four cubes do not, and non-negative cubes need up to nine.
