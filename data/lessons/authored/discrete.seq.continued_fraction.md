# Continued fraction expansions

A continued fraction expands a number as a nested sequence of integer parts and reciprocals. Truncating the expansion gives convergents, which are the best rational approximations with small denominators.

## The expansion

The algorithm repeatedly takes the integer part and inverts the fractional part. Rational inputs terminate and irrational inputs continue forever.

## Convergents

The truncations satisfy a two-term recurrence. Even convergents lie below the value and odd convergents above, alternating toward it.

## Best approximation

No fraction with a smaller denominator is closer to the target. That optimality is what makes continued fractions useful for rational reconstruction.

To check your understanding, take the integer part, truncate the expansion and compare denominators.

Continued fractions encode a number by its integer-part sequence. The convergent recurrence is the same second-order linear recurrence that appears throughout the domain.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (convergents satisfy a two-term recurrence)

Write a continued fraction $[a_0; a_1, a_2, \dots]$ with convergents $p_n/q_n$. Then

$$p_n = a_np_{n-1} + p_{n-2}, \qquad q_n = a_nq_{n-1} + q_{n-2},$$

with $p_{-1} = 1$, $p_{-2} = 0$, $q_{-1} = 0$, $q_{-2} = 1$. Consequently $|x - p_n/q_n| < 1/(q_nq_{n+1})$.

## Proof

Both recurrences are proved by induction on $n$. The convergent $[a_0; \dots, a_n]$ is obtained from $[a_0; \dots, a_{n-1}]$ by replacing $a_{n-1}$ with $a_{n-1} + 1/a_n$; writing the fraction as a ratio of linear functions of that substitution gives the stated update, and the base cases are the empty and single-term fractions. The error bound follows because the convergents straddle the value: consecutive convergents lie on opposite sides, so $|x - p_n/q_n| < |p_{n+1}/q_{n+1} - p_n/q_n| = 1/(q_nq_{n+1})$, using $p_{n+1}q_n - p_nq_{n+1} = \pm1$, itself an induction from the same recurrences.

## Worked example

Compute the convergents of $\sqrt2 = [1; 2, 2, 2, \dots]$.

**Step 1.** $p_0/q_0 = 1/1$.

**Step 2.** $p_1 = 2(1) + 1 = 3$, $q_1 = 2(1) + 0 = 2$, so $3/2 = 1.5$.

**Step 3.** $p_2 = 2(3) + 1 = 7$, $q_2 = 2(2) + 1 = 5$, so $7/5 = 1.4$.

**Step 4.** $p_3 = 2(7) + 3 = 17$, $q_3 = 2(5) + 2 = 12$, so $17/12 \approx 1.416667$.

**Answer.** The convergent $17/12$ approximates $\sqrt2 \approx 1.414214$ with error $0.002453$.

**Check.** The bound gives $1/(q_3q_4)$ with $q_4 = 2(12) + 5 = 29$, so $1/348 \approx 0.002874$, which is larger than the actual error as claimed.

### Common mistake

Reusing $a_n$ for the numerator update but the previous partial quotient for the denominator, or starting the index at $1$. Both recurrences use the same $a_n$; a mismatch produces convergents that do not alternate around the value.
