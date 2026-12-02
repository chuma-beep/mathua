# The Frobenius coin problem

The Frobenius coin problem asks for the largest amount that cannot be formed from given coin denominations. For two coprime coins there is a closed formula.

## Two coins

With coprime denominations a and b, the largest unrepresentable amount is a b minus a minus b. Every larger amount is representable.

## The count

The number of unrepresentable amounts is a minus one times b minus one divided by two. The formula counts the holes in the numerical semigroup.

## More coins

With three or more denominations no closed formula is known in general. The problem becomes a computation in a numerical semigroup.

To check your understanding, multiply the coins, subtract one from each and compare with two coins.

Two coprime coins produce a finite gap set with an exact size, and the largest gap is the most useful single number in it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Frobenius coin problem for two denominations)

Let $a,b$ be coprime positive integers. The largest integer not expressible as $ax+by$ with $x,y\ge0$ is $ab-a-b$, and exactly $(a-1)(b-1)/2$ positive integers are not expressible.

## Proof

First, $ab-a-b$ is not expressible: if $ab-a-b=ax+by$ then $a(b-1-x)=b(y+1)$, and coprimality forces $b\mid b-1-x$, so $x\ge b-1$, whence $ax\ge ab-a$ and the left side would be negative. Second, every $n>ab-a-b$ is expressible: write $n=qa+r$ with $0\le r<a$ and choose $q$ so that $q\ge0$; among the numbers $n-ka$ for $k=0,\dots,b-1$ one is divisible by $b$ because $b$ is coprime to $a$, and the largest such choice keeps the multiplier of $b$ non-negative precisely when $n>ab-a-b$. The count follows by pairing each non-representable $m$ with $ab-a-b-m$.

## Worked example

With $a=3$, $b=5$: the bound is $15-3-5=7$, and indeed $7$ is not a sum of $3$s and $5$s, while $8=3+5$, $9=3+3+3$, $10=5+5$, $11=3+3+5$, $12=3\cdot4$, $13=3+5+5$, $14=3\cdot3+5$, and every larger number follows by adding 3s. The count is $(2)(4)/2=4$: the failures are $1,2,4,7$.

**Check.** $8,9,10$ are three consecutive representable numbers, so every larger one is representable by adding 3s; $7$ is the last gap.

### Common mistake

Using $ab-1$ or $ab$ as the bound. The correct largest gap is $ab-a-b$, which is smaller; for $(3,5)$ it is 7, not 14.
