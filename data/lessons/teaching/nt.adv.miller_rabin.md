# The Miller-Rabin Test

**Miller-Rabin test:** Write $n-1 = 2^s d$ with $d$ odd. For a base $a$, compute $a^d \bmod n$; if it is 1 or $-1$, the base passes; otherwise square repeatedly up to $s-1$ times, and the base passes if a $-1$ appears. If no $-1$ appears, $a$ is a witness that $n$ is composite.

## Strong probable primes

A number that passes for a base is a strong probable prime to that base. Every prime passes for every base coprime to it; a composite that passes is a strong pseudoprime. The test strengthens Fermat's congruence by examining the square roots of 1 that appear on the way to $a^{n-1}$.

## Worked: a base that exposes 9

1. Take $n = 9$, so $n-1 = 8 = 2^3 \cdot 1$, with $s = 3$ and $d = 1$.
2. For base $a = 2$, $2^1 = 2$, then $2^2 = 4$, then $2^4 = 7 \pmod 9$; no $-1$ appears.
3. So 2 is a witness and 9 is composite.

## Error control and witnesses

A single passing base is not proof. For a composite $n$, at most one quarter of the bases are liars, so $k$ independent random bases leave a false-positive probability at most $4^{-k}$. Deterministic variants use a fixed small set of bases that is sufficient up to a stated bound. Carmichael numbers defeat Fermat's test but not Miller-Rabin.

## Theorem (Miller-Rabin errs with probability at most $4^{-k}$)

Write $n-1=2^{s}d$ with $d$ odd. If $n$ is an odd prime then for every base $a$ either $a^{d}\equiv 1$ or $a^{2^{r}d}\equiv -1\pmod n$ for some $0\le r<s$. For composite $n$ at most one quarter of the bases $a\in[1,n-1]$ survive, so $k$ independent rounds give error at most $4^{-k}$.

## Proof

For prime $n$ the group is cyclic of order $n-1$, and $a^{n-1}\equiv 1$ forces the square-root chain from $a^{d}$ to end at $1$, so the last non-$1$ element must be $-1$. For composite $n$ the survivors form a proper subgroup of the units unless $n$ is a Carmichael-like strong pseudoprime, and the standard group-theoretic count bounds that subgroup by a quarter of the residues.

## Worked example

Test $n=561$, a Carmichael number, with base $a=2$.

**Step 1.** $561-1=560=2^{4}\cdot 35$, so $s=4$ and $d=35$.

**Step 2.** $2^{35}\equiv 263\pmod{561}$, which is neither $1$ nor $-1$.

**Step 3.** Square: $263^{2}\equiv 166$, then $166^{2}\equiv 67$, then $67^{2}\equiv 1\pmod{561}$.

**Step 4.** A $1$ appeared without a preceding $-1$, so the chain violates the prime condition.

**Answer.** $561$ is composite, and indeed $561=3\cdot 11\cdot 17$.

**Check.** $67\ne -1$ and $67^{2}\equiv 1$, which is impossible modulo a prime because the only square roots of $1$ are $\pm1$.

### Common mistake

Concluding "prime" from $a^{n-1}\equiv 1$ alone. Carmichael numbers pass that test for every coprime base; the strong condition with the squaring chain is what exposes them.
