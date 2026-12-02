# Fibonacci numbers

The Fibonacci sequence starts with two ones and adds the previous two terms. Its ratios approach the golden ratio and its closed form involves that ratio.

## The recurrence

Each term is the sum of the two before it, so the sequence grows exponentially rather than linearly.

## The golden ratio

The ratio of consecutive terms tends to the positive root of x squared equals x plus one, which is the golden ratio.

## Identities

Sums of consecutive Fibonacci numbers produce a shifted Fibonacci number, a fact proved by induction on the index.

To check your understanding, add two terms, form the ratio and sum consecutive terms.

The Fibonacci recurrence is second order, so it needs two initial values.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a telescoping identity for Fibonacci numbers)

Let $F_1 = F_2 = 1$ and $F_{n+1} = F_n + F_{n-1}$ for $n \ge 2$. Then

$$\sum_{k=1}^{n} F_k = F_{n+2} - 1.$$

## Proof

Induction on $n$. For $n = 1$: the left side is $F_1 = 1$ and the right side is $F_3 - 1 = 2 - 1 = 1$. Assume the identity at $n$. Then

$$\sum_{k=1}^{n+1} F_k = \bigl(F_{n+2} - 1\bigr) + F_{n+1} = \bigl(F_{n+2} + F_{n+1}\bigr) - 1 = F_{n+3} - 1,$$

using the defining recursion. By induction the identity holds for every $n \ge 1$.

## Worked example

**Step 1.** List the first eight Fibonacci numbers: $1, 1, 2, 3, 5, 8, 13, 21$.

**Step 2.** Sum the first six: $1 + 1 + 2 + 3 + 5 + 8 = 20$.

**Step 3.** Apply the identity: $F_{6+2} - 1 = F_8 - 1 = 21 - 1 = 20$.

**Answer.** $\sum_{k=1}^{6} F_k = 20$, and the identity gives the same value.

**Check.** Summing the first three by hand gives $4$, and $F_5 - 1 = 5 - 1 = 4$; summing the first four gives $7$, and $F_6 - 1 = 8 - 1 = 7$.

### Common mistake

Guessing $\sum_{k=1}^{n} F_k = F_{n+1}$, which is short by one. For $n = 6$ that guess gives $13$ against the true $20$. The correct shift is $F_{n+2} - 1$; a pattern read from only the first two cases ($1 = F_2$ and $1+1 = F_3$) invites exactly this error.
