# Additive bases

An additive basis of order h represents every positive integer as a sum of h elements of the set. Waring's problem is the statement that powers form such a basis.

## The order

The order of a basis is the smallest h for which every integer is a sum of h elements. Squares have order four by Lagrange's theorem.

## Counting elements

A basis of order h cannot be too sparse. Counting the possible sums of h elements bounds the size of the set below the h-th root of the target.

## Examples

Cubes have order nine, and the general power case is Waring's problem. The positive integers themselves form a basis of order one.

To check your understanding, define the order, count sums and name the cube order.

Additive bases are sets that cover all integers by repeated sums, and the order is the number of repetitions required.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Lagrange's four-square basis)

Every non-negative integer is a sum of four squares, so the squares form an additive basis of order $4$ for $\mathbb N_0$: writing $S=\{n^2\}$, every $n\in hS$ for $h=4$.

## Proof sketch

Euler's identity
$$(a^2+b^2+c^2+d^2)(e^2+f^2+g^2+h^2)=p^2+q^2+r^2+s^2$$
shows the set of sums of four squares is closed under multiplication. It remains to write every prime $p$ as a sum of four squares; that follows from a pigeonhole argument giving $mp=a^2+b^2+1$ for some $1\le m<p$, then descending on $m$ by an algebraic identity until $m=1$. Products of primes then cover all $n$.

## Worked example

Write $23$ as a sum of four squares.

**Step 1.** Take the largest square not exceeding $23$: $4^2=16$, remainder $7$.

**Step 2.** Largest square not exceeding $7$: $2^2=4$, remainder $3$.

**Step 3.** Largest square not exceeding $3$: $1^2=1$, remainder $2$.

**Step 4.** Largest square not exceeding $2$: $1^2=1$, remainder $1$... which needs a fifth term, so backtrack: use $23=9+9+4+1$.

**Answer.** $23=3^2+3^2+2^2+1^2$.

**Check.** $9+9+4+1=23$. Three squares would need $23\ne4^a(8b+7)$; here $23\equiv7\pmod8$, so three are impossible and four are necessary.

### Common mistake

Assuming the greedy choice of the largest square always works. It can strand a remainder that no single square fits, as the fourth step above shows.
