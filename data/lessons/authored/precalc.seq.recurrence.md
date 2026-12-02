# Closed forms for first-order recurrences

A linear recurrence expresses each term from earlier terms. For a first-order recurrence with a constant multiplier, the closed form is a geometric sequence.

## Iterating

Repeated substitution expresses the nth term in terms of the first term and the multiplier raised to a power.

## The closed form

A recurrence of the form a(n+1) = r a(n) has solution a(n) = a(0) r to the n, which is a geometric sequence.

## Affine recurrences

Adding a constant produces a shifted geometric sequence. The fixed point of the recurrence reveals the shift.

To check your understanding, substitute repeatedly, identify the ratio and find the fixed point.

A closed form replaces iteration, so it can be evaluated at any index directly.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (closed form of a first-order linear recurrence)

Let $a_{n+1} = r a_n + c$ with $r \ne 1$, starting from $a_1$. Then

$$a_n = r^{\,n-1}a_1 + c\,\frac{r^{\,n-1} - 1}{r - 1}.$$

The fixed point $L = \frac{c}{1-r}$ satisfies $L = rL + c$, and the distance obeys $a_n - L = r^{\,n-1}(a_1 - L)$.

## Proof

Put $b_n = a_n - L$ with $L = c/(1-r)$. Then

$$b_{n+1} = a_{n+1} - L = r a_n + c - L = r(a_n - L) + \bigl(rL + c - L\bigr) = r b_n,$$

because $rL + c = L$ by the definition of $L$. So $(b_n)$ is geometric with ratio $r$: $b_n = r^{n-1}b_1$. Rewriting $a_n = L + r^{n-1}(a_1 - L)$ and substituting $L = c/(1-r)$ gives the stated formula.

## Worked example

**Step 1.** For $a_{n+1} = 2a_n + 3$ with $a_1 = 1$, the fixed point solves $L = 2L + 3$, so $L = -3$.

**Step 2.** Shift: $b_1 = a_1 - L = 1 - (-3) = 4$, and $b_n = 4\cdot 2^{n-1}$.

**Step 3.** Return: $a_n = -3 + 4\cdot 2^{n-1}$.

**Answer.** $a_n = 4\cdot 2^{n-1} - 3$; for instance $a_4 = 4\cdot 8 - 3 = 29$.

**Check.** Iterate the recursion: $a_1 = 1$, $a_2 = 5$, $a_3 = 13$, $a_4 = 29$, matching the closed form at $n = 4$.

### Common mistake

Applying the geometric sum formula directly to $(a_n)$ and forgetting the constant term. For $a_1 = 1$ that error predicts $a_4 = 16$, while the true value is $29$; the shift by the fixed point is what converts the recurrence into a geometric one.
