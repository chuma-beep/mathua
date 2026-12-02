# The exponent of a prime in a factorial

## Powers of the prime in the factorial

A factorial multiplies every number up to n, and each of them may contain several copies of a prime. The exponent of that prime in the whole product is the total number of copies across all the factors.

So the question is a counting one, and the count can be taken by powers rather than by factoring each number.

## Counting with floors

The multiples of the prime up to n each contribute one copy, giving the floor of n divided by the prime. Multiples of its square contribute a second copy, multiples of its cube a third, and so on until the power exceeds n.

Adding those floors gives the exponent, and the sum terminates because the powers eventually pass n.

## Why each power is counted once

A number divisible by the cube of the prime is counted at the first power, at the square and at the cube, which is exactly the three copies it contains. Counting by powers instead of by numbers is what makes the method short.

That is Legendre's formula, and it is the standard way to get the exponent of a prime in a factorial without any factorisation at all.

## Theorem (Legendre's formula)

For a prime $p$ and $n\ge1$, the exponent of $p$ in $n!$ is
$$v_p(n!)=\sum_{k\ge1}\left\lfloor \frac{n}{p^k}\right\rfloor .$$

## Proof

Count pairs $(m,j)$ with $1\le m\le n$ and $p^j\mid m$. For fixed $j$ there are $\lfloor n/p^j\rfloor$ multiples of $p^j$. Each $m$ contributes one pair for every $j\le v_p(m)$, so the total number of pairs is $\sum_{m\le n} v_p(m)=v_p(n!)$. The sum stops once $p^k>n$.

## Worked example

**Step 1.** Take $p=3$, $n=100$.

**Step 2.** Terms: $\lfloor100/3\rfloor=33$, $\lfloor100/9\rfloor=11$, $\lfloor100/27\rfloor=3$, $\lfloor100/81\rfloor=1$, and $\lfloor100/243\rfloor=0$.

**Step 3.** Add: $33+11+3+1=48$.

**Answer.** $v_3(100!)=48$.

**Check.** Count multiples of 3 up to 100: 33. Of those, multiples of 9 contribute a second factor: 11. Multiples of 27 a third: 3. Multiples of 81 a fourth: 1. Total 48, and no multiple of 243 exists.

### Common mistake

Using $\lfloor n/p\rfloor$ alone (33) and ignoring the higher powers of $p$. The three extra rows add 15 more factors of 3.
