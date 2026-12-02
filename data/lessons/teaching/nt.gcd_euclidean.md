# Euclidean Algorithm for GCD

The **greatest common divisor (GCD)** of two integers is the largest integer that divides both without remainder. The **Euclidean algorithm** is an efficient method for finding the GCD.

## The Euclidean Algorithm

Given integers $a$ and $b$ with $a > b > 0$:
1. Divide $a$ by $b$: $a = bq + r$ where $0 \le r < b$
2. If $r = 0$, then $\gcd(a, b) = b$
3. Otherwise, replace $(a, b)$ with $(b, r)$ and repeat

## Worked: gcd of 252 and 105

Find $\gcd(252, 105)$.

Step 1: $252 = 105 \times 2 + 42$
Step 2: $105 = 42 \times 2 + 21$
Step 3: $42 = 21 \times 2 + 0$

The last nonzero remainder is 21, so $\gcd(252, 105) = 21$.

## Worked: gcd of 48 and 18

Find $\gcd(48, 18)$.

Step 1: $48 = 18 \times 2 + 12$
Step 2: $18 = 12 \times 1 + 6$
Step 3: $12 = 6 \times 2 + 0$

$\gcd(48, 18) = 6$

## Why It Works

Any common divisor of $a$ and $b$ also divides $r = a - bq$, so $\gcd(a,b) = \gcd(b,r)$. The remainders get smaller each step, eventually reaching zero.

**Practice:**
- $\gcd(1071, 462)$
- $\gcd(123, 45)$

## Theorem (the Euclidean algorithm)

For integers $a>b>0$, let $r_0=a$, $r_1=b$, and $r_{i+1}$ be the remainder of $r_{i-1}$ on division by $r_i$. Then the last nonzero remainder is $\gcd(a,b)$.

## Proof

Each step satisfies $\gcd(r_{i-1},r_i)=\gcd(r_i,r_{i+1})$, because any common divisor of $r_{i-1}$ and $r_i$ divides $r_{i-1}-q_ir_i=r_{i+1}$, and conversely any common divisor of $r_i$ and $r_{i+1}$ divides $r_{i-1}=q_ir_i+r_{i+1}$. The remainders strictly decrease and stay non-negative, so the process stops; at the last step one remainder is zero, and $\gcd(r,0)=r$. By the equalities along the way that final $r$ is $\gcd(a,b)$.

## Worked example

**Step 1.** $1071 = 2\cdot 462 + 147$.

**Step 2.** $462 = 3\cdot 147 + 21$.

**Step 3.** $147 = 7\cdot 21 + 0$, so the last nonzero remainder is 21.

**Answer.** $\gcd(1071,462)=21$.

**Check.** $1071 = 3\cdot 7\cdot 51 = 3\cdot 7\cdot 3\cdot 17$ and $462 = 2\cdot 3\cdot 7\cdot 11$; the shared part is $3\cdot 7=21$.

### Common mistake

Stopping at the first remainder instead of running until the remainder is zero, which reports 147 or 21 depending on where the loop is cut.
