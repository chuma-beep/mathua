# Universal hashing

Universal hashing chooses a hash function at random from a family with a proven collision bound. Randomness replaces the adversary's knowledge of the function.

## The family

For a prime p and a table size m, the functions a x plus b modulo p, then modulo m, form a universal family when a is nonzero.

## Collision probability

For any two distinct keys, the probability that a random member of the family collides is at most one over m. That bound is what makes the expected chain length constant.

## Choosing parameters

The prime must exceed every key, and the pair of parameters ranges over p times p minus one choices. Sampling uniformly from that set is the whole implementation.

To check your understanding, choose a prime, fix two keys and bound the keys.

Universal hashing makes worst-case behaviour improbable rather than impossible, and the collision bound is its only promise.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the classic family is universal)

Let $p$ be prime with $p>m$, and for $a\in\{1,\dots,p-1\}$ and $b\in\{0,\dots,p-1\}$ define
\[
h_{a,b}(x)=\bigl((ax+b)\bmod p\bigr)\bmod m .
\]
Then for any distinct $x,y\in\{0,\dots,p-1\}$,
\[
\Pr_{a,b}\bigl[h_{a,b}(x)=h_{a,b}(y)\bigr]\le\frac1m .
\]

## Proof

Fix $x\ne y$. As $(a,b)$ ranges over the $p(p-1)$ pairs, the map $(a,b)\mapsto(ax+b,\,ay+b)\bmod p$ is a bijection onto pairs $(r,s)$ with $r\ne s$: given $r,s$ one solves $a=(r-s)(x-y)^{-1}$ and $b=r-ax$, and $a\ne0$ because $r\ne s$.

So the pair of residues $(r,s)$ is uniform over the $\binom{p}{2}$-sized set of distinct pairs. A collision happens when $r\equiv s\pmod m$. For each residue class mod $m$ inside $\{0,\dots,p-1\}$ of size $c_i$, the number of ordered pairs with both entries in that class is $c_i(c_i-1)$. Hence the collision probability is
\[
\frac{\sum_i c_i(c_i-1)}{p(p-1)}\le\frac{\max_i c_i}{p}\cdot\frac{\sum_i (c_i-1)}{p-1}\le\frac{\lceil p/m\rceil}{p}\le\frac1m,
\]
using $c_i\le\lceil p/m\rceil$ and $\sum_i c_i=p$.

## Worked example

Take $p=7$, $m=3$, and the pair $x=0$, $y=3$.

**Step 1.** There are $p(p-1)=42$ functions in the family.

**Step 2.** The theorem bounds the number of colliding functions by $42/3=14$.

**Step 3.** Check one member: $a=2$, $b=1$ gives $h(0)=1\bmod3=1$ and $h(3)=7\bmod7\bmod3=0$, no collision.

**Step 4.** Check a colliding member: $a=1$, $b=0$ gives $h(0)=0$ and $h(3)=3\bmod3=0$, a collision.

**Answer.** Collisions exist but are bounded by $1/3$; a count over the family confirms at most $14$ of the $42$ functions collide on this pair.

**Check.** The naive alternative $h(x)=x\bmod m$ collides on this pair for **every** choice of parameters, a rate of $1$ rather than $1/m$ — the reason the extra mod $p$ layer matters.

### Common mistake

Dropping the outer mod and using $h_{a,b}(x)=(ax+b)\bmod p$ with $m=p$; that is universal but only when the range is the field, and using it with a smaller range breaks the argument. The other error is allowing $a=0$, which makes every value equal for all inputs.
