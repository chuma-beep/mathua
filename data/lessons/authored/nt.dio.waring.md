# Waring's problem

Waring's problem asks how many k-th powers are needed to represent every positive integer. For every k the answer is finite, and the exact value is known.

## The function g(k)

The least number of k-th powers that represents every positive integer is g of k. Hilbert proved it exists, and the formula was settled later.

## The formula

For k at least two, g of k equals two to the k plus the floor of three halves to the k, minus two. The formula is exact, not an upper bound.

## Small cases

Four squares suffice by Lagrange, nine cubes suffice, and the count grows quickly. The growth is dominated by the power of two.

To check your understanding, define the least count, raise two to k and recall four squares.

Waring's function is one of the rare exact formulas in additive number theory, and its main term is a power of two.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Waring's problem for cubes)

Every non-negative integer is a sum of at most nine non-negative cubes, so $g(3)=9$; and every sufficiently large integer is a sum of at most seven cubes, so $G(3)\le7$.

## Proof

The value $g(3)=9$ follows from the two extremal examples $23=2\cdot2^3+7\cdot1^3$ and $239=2\cdot4^3+4\cdot3^3+3\cdot1^3$, both needing nine cubes, together with Hilbert's theorem that some fixed number of cubes always suffices. The claim $G(3)\le7$ is a 20th-century circle-method result (Linnik, then Vaughan): the major arcs give the main term and the minor arcs are bounded by Weyl sums, leaving only finitely many exceptions, checked by computation.

## Worked example

Check the extremal number 239: $2\cdot4^3=128$, $4\cdot3^3=108$, $3\cdot1^3=3$, total $128+108+3=239$ with $2+4+3=9$ cubes. Eight cubes cannot do it: the largest usable cube is $5^3=125$, and a case check on the number of $4^3$ and $3^3$ terms leaves a remainder no combination of eight cubes fills.

**Check.** $239=128+108+3$ with nine terms and no representation with eight, which is why $g(3)$ cannot be smaller than 9.

### Common mistake

Reading $G(3)\le7$ as $g(3)\le7$. The two functions differ: $g(k)$ must work for every integer including small ones, while $G(k)$ only governs sufficiently large integers, and the small cases are exactly what force $g(3)=9$.
