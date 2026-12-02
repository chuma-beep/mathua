# The remainder and factor theorems

## The remainder theorem

Dividing a polynomial \(p(x)\) by \(x - c\) leaves a remainder, and the remainder theorem says that remainder is exactly \(p(c)\). The division is exact when \(p(c) = 0\), which is the factor theorem: \(x - c\) is a factor precisely when \(c\) is a zero.

For \(p(x) = x^3 + 2x^2 - x + 3\) divided by \(x - 2\), the remainder is \(8 + 8 - 2 + 3 = 17\), which is one substitution instead of a long division.

## Why it works

Dividing gives \(p(x) = (x-c)q(x) + r\), where \(r\) is a constant because the divisor is linear. Substituting \(x = c\) kills the first term and leaves \(p(c) = r\), which is the whole proof.

## Finding zeros

A zero of \(p\) is a value where the remainder is zero, so the theorem turns the search for factors into evaluation. Testing the candidates the rational-root theorem produces and keeping the ones that give zero is how a short list becomes the actual roots.

The theorem does not say how to guess a candidate, and it says nothing about how many roots exist, which is the fundamental theorem of algebra.

## Theorem (remainder theorem)

Let $p$ be a polynomial and $c$ a real number. The remainder on dividing $p(x)$ by $x-c$ is $p(c)$.

## Proof

The division algorithm for polynomials gives unique $q$ and a constant $r$ with
$$p(x) = (x-c)q(x) + r .$$
Substituting $x = c$ kills the first term, leaving $p(c) = 0\cdot q(c) + r = r$. So the remainder equals the value at $c$. In particular $x-c$ divides $p$ exactly when $p(c)=0$.

## Worked example

**Step 1.** Take $p(x) = 2x^3 - 3x^2 + 4x - 5$ and $c = 2$.

**Step 2.** Synthetic division with $2$: bring down $2$; multiply by $2$ to get $4$ and add to $-3$, giving $1$; multiply by $2$ to get $2$ and add to $4$, giving $6$; multiply by $2$ to get $12$ and add to $-5$, giving $7$. The bottom row is $2,\ 1,\ 6,\ 7$, so the remainder is $7$.

**Step 3.** Check directly: $p(2) = 16 - 12 + 8 - 5 = 7$. The two agree.

**Answer.** The remainder is $7$, so $p(x) = (x-2)(2x^2 + x + 6) + 7$.

**Check.** Expand $(x-2)(2x^2+x+6) = 2x^3 + x^2 + 6x - 4x^2 - 2x - 12 = 2x^3 - 3x^2 + 4x - 12$; adding $7$ recovers $p$.

### Common mistake

Reading the last entry of the synthetic row as $q(c)$ rather than the remainder, or dividing by $x+2$ and substituting $x=2$. Dividing by $x-c$ always means substituting the root $c$, and dividing by $x+2$ means $c=-2$.
