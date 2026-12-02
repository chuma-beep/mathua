# Primitive Pythagorean triples

## Euclid's formula

Whole-number solutions of the Pythagorean equation can be produced from two integers: the triple is the difference of their squares, twice their product, and the sum of their squares. Every primitive triple arises this way from exactly one pair.

So generating triples is choosing a pair and evaluating three expressions, with no search over the numbers involved.

## Why coprime and opposite parity

The conditions on the pair are what make the triple primitive rather than a multiple of a smaller one. If the two share a factor, all three entries share it; if they have the same parity, the entries are all even.

Both conditions are therefore about dividing out a common factor, and dropping either produces a triple that is a scaled copy of a smaller one.

## Checking a triple

A triple is verified by squaring and adding, which is one line. A primitive triple can also be recognised by the fact that its hypotenuse is odd and exactly one leg is even, and that the three entries have no common factor.

Those checks are worth running because a formula with two conditions is easy to apply with one of them missed.

## Theorem (which numbers are hypotenuses)

An integer $c>1$ is the hypotenuse of a right triangle with integer legs if and only if $c$ has a prime factor congruent to $1$ modulo $4$.

## Proof

Suppose $a^{2}+b^{2}=c^{2}$ with $a,b>0$. Divide out the common factor to get a primitive triple with hypotenuse $c_{0}=m^{2}+n^{2}$, $m>n$, $\gcd(m,n)=1$, of opposite parity. Every prime $q\equiv 3\pmod 4$ dividing $m^{2}+n^{2}$ divides both $m$ and $n$ (as in the two-squares argument), contradicting coprimality; and $m^{2}+n^{2}\equiv 1\pmod 4$, so at least one prime factor is $\equiv 1\pmod 4$. That prime divides $c_{0}$ and hence $c$. Conversely, if $p\equiv 1\pmod 4$ divides $c$, write $p=r^{2}+s^{2}$ and set $k=c/p$; then
$$(k(r^{2}-s^{2}))^{2}+(2krs)^{2}=k^{2}(r^{2}+s^{2})^{2}=(kp)^{2}=c^{2}.$$

## Worked example

Show $65$ is a hypotenuse and find a triangle.

**Step 1.** $65=5\cdot 13$ has the prime $5\equiv 1\pmod 4$, so $65$ qualifies.

**Step 2.** Use $p=5=1^{2}+2^{2}$ and $k=13$.

**Step 3.** Legs: $|k(r^{2}-s^{2})|=|13(1-4)|=39$ and $2krs=2\cdot13\cdot1\cdot2=52$.

**Answer.** $(39,52,65)$ is a right triangle, since $39^{2}+52^{2}=1521+2704=4225=65^{2}$.

**Check.** The hypotenuse rule also predicts $15$ works: $15=3\cdot 5$, and $(9,12,15)$ has $81+144=225=15^{2}$. For $c=21=3\cdot 7$ there is no prime $1\bmod 4$, and indeed no triangle exists.

### Common mistake

Checking only whether the triple is primitive. A multiple of a primitive triple has a hypotenuse sharing the same $1\bmod 4$ prime, so non-primitive triples such as $(9,12,15)$ must also be counted.
