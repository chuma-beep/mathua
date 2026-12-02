# Lagrange's Four-Square Theorem

## Lagrange's Theorem

Lagrange's four-square theorem states that every nonnegative integer is a sum of four integer squares. One square is sometimes enough, two squares cover many numbers, and three squares cover all numbers except those of the form four to the a times eight b plus seven. The theorem guarantees that the fourth square is always available.

## Two and Three Squares

The proof can be organised through Euler's four-square identity, which expresses a product of two sums of four squares as another sum of four squares. It is therefore enough to prove the result for primes. A counting argument then shows that every prime is a sum of four squares, and multiplicativity extends the result to all integers.

## Counting Representations

Counting representations is a separate and more delicate question. The number of ordered representations of n as a sum of four squares is eight times the sum of the divisors of n that are not divisible by four. The formula lets you answer representation questions without listing every quadruple, and it shows how quickly the count grows with n.

## Theorem (Lagrange's four-square theorem)

Every nonnegative integer is a sum of four integer squares.

## Proof

The Euler identity
$$(a^2+b^2+c^2+d^2)(w^2+x^2+y^2+z^2)=(aw-bx-cy-dz)^2+\cdots$$
shows that sums of four squares are closed under multiplication, so it suffices to prove the claim for primes and use induction on the number of prime factors.

For a prime $p$, choose $r$ with $r^2\equiv-1\pmod p$ (possible for odd $p$ via Wilson) and consider the $p+1$ integers $0,1,r,2,r+1,\dots$; two of the $(p+1)/2$ values of $a$ and the $(p+1)/2$ values of $-b^2-1$ must agree modulo $p$, giving $a^2+b^2+1\equiv0\pmod p$ with $a,b\le (p-1)/2$, so $a^2+b^2+1=mp$ with $m<p$.

Now take the least $m>1$ with $mp$ a sum of four squares and descend: from $mp=a_1^2+\cdots+a_4^2$ choose residues $b_i$ closest to $a_i$ and note $b_1^2+\cdots+b_4^2=mq$ with $q<m<p$, then use the identity to express $qm^2p$ as a sum of four squares each divisible by $m$, giving a smaller $m$.

## Worked example

Write 23 as four squares.

**Step 1.** Largest square below 23 is 16, leaving 7.

**Step 2.** Largest square below 7 is 4, leaving 3.

**Step 3.** Largest square below 3 is 1, leaving 2, which is $1+1$.

**Answer.** $23=16+4+1+1$, so $23=4^2+2^2+1^2+1^2$. Also $23=9+9+4+1$.

**Check.** $16+4+1+1=23$ and each of $16,4,1,1$ is a square.

### Common mistake

Believing three squares always suffice: Legendre's criterion says $n=4^a(8b+7)$ needs four, and 7, 15, 23 are the first such numbers.
