# Sums of consecutive integers

Many integers are sums of two or more consecutive positive integers. The obstruction is exactly a power of two.

## Odd divisors

The number of ways to write n as a sum of consecutive positive integers equals the number of odd divisors of n. Excluding the one-term sum leaves the odd divisors greater than 1. This is the counting principle behind the family.

## The shortest block

A block of length k starts at a and ends at a plus k minus 1. Its sum is k times 2a plus k minus 1 divided by 2. To find the shortest block, test k from 2 upward until a is a positive integer.

## Powers of two

A positive integer is a sum of two or more consecutive positive integers exactly when it is not a power of two. Powers of two have no odd divisor greater than 1. Every other integer has at least one such representation.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Gauss's criterion for sums of consecutive positive integers)

A positive integer $n$ is a sum of two or more consecutive positive integers if and only if $n$ is not a power of $2$.

## Proof

A sum of $k\ge2$ consecutive integers starting at $a\ge1$ equals $kn+\frac{k(k-1)}{2}$ with the shift absorbed, i.e. $n=k\bigl(a+\frac{k-1}{2}\bigr)$. If $k$ is odd then $k\mid n$ and $k\ge3$ is an odd divisor. If $k$ is even then $n=\frac{k}{2}(2a+k-1)$ where $2a+k-1$ is odd and greater than $1$, so $n$ has an odd divisor. Either way $n$ has an odd divisor exceeding $1$, hence is not a power of $2$. Conversely if $n=2^{s}m$ with $m>1$ odd, the $m$ consecutive integers centred at $2^{s}$ sum to $n$ when $2^{s}\ge\frac{m-1}{2}$, and otherwise the $2^{s+1}$-term block centred appropriately gives a positive sum; in both cases the terms are positive because $m$ can be split as $m=uv$ with a suitable odd part.

## Worked example

Express $15$ as such a sum.

**Step 1.** $15$ is not a power of $2$, so a representation exists.

**Step 2.** Its odd divisors above $1$ are $3,5,15$.

**Step 3.** With $k=3$: $15=4+5+6$. With $k=5$: $15=1+2+3+4+5$. With $k=15$ the start would be non-positive, so it is excluded.

**Answer.** $15=4+5+6=1+2+3+4+5$, two valid representations.

**Check.** $8$ is a power of $2$: its candidate blocks $2+3+4=9$, $1+2+3=6$, $3+4+5=12$ all miss, consistent with the theorem.

### Common mistake

Allowing zero or negative starting terms. $15=0+1+2+3+4+5$ and $15=7+8$ are legitimate integer sums but the second uses a positive start and the first does not; the theorem is about positive terms, and dropping that condition makes every number a sum of consecutive integers.
