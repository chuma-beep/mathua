# Taxicab numbers

A taxicab number is the smallest integer expressible as a sum of two positive cubes in a given number of ways. The first few are famous for their size.

## Two cubes

The smallest number that is a sum of two positive cubes in two ways is one thousand seven hundred and twenty-nine. Its representations are one cubed plus twelve cubed and nine cubed plus ten cubed.

## Three ways

The smallest number with three representations is eighty-seven million five hundred thirty-nine thousand three hundred nineteen. The count grows explosively with the number of representations.

## Checking a representation

A single representation is verified by computing two cubes and adding them. Verifying minimality requires checking every smaller integer, which is why the numbers are large.

To check your understanding, cube the pair, count representations and compute both cubes.

Taxicab numbers measure how often sums of two cubes collide, and collisions become rare as the bound grows.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the taxicab number 1729)

$1729$ is the smallest positive integer expressible as a sum of two positive cubes in two different ways.

## Proof

The two expressions are $1729=1^3+12^3=9^3+10^3$, both verified by arithmetic. Minimality is a finite check: for each $c<1729$, list the cubes $1,8,27,64,125,216,343,512,729,1000,1331$ below $c$ and test whether $c$ minus a cube is a cube, counting representations. The check shows no smaller $c$ has two representations.

## Worked example

$1^3+12^3=1+1728=1729$ and $9^3+10^3=729+1000=1729$. Neighbouring candidates fail: $1728=12^3$ has the single representation $0^3+12^3$ (and no second with positive cubes); $1720=12^3-8$ is not a sum of two positive cubes; $1709=12^3-19$ likewise. The next taxicab number is $4104=2^3+16^3=9^3+15^3$.

**Check.** $1+1728=729+1000=1729$, and the enumeration of cubes below 1729 finds no earlier double representation.

### Common mistake

Confusing the taxicab condition with distinct ordered pairs versus unordered. $1^3+12^3$ and $12^3+1^3$ are the same representation, and a count that treats them as different would wrongly make $1728$ or even $2=1^3+1^3$ a taxicab number.
