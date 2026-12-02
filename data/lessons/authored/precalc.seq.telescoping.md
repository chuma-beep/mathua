# Telescoping sums

A telescoping sum cancels almost every term because each term is written as a difference of consecutive values. Only the first and last pieces survive.

## Partial fractions

A rational term can often be split into a difference, which is the usual way to create a telescoping sum.

## Cancellation

Write the first few and last few terms to see which survive. Usually the sum reduces to one endpoint minus the other.

## Infinite case

For an infinite telescoping sum the value is the limit of the partial sums, which exists exactly when the surviving endpoint converges.

To check your understanding, split the term, list early terms and take partial sums.

The cancellation is structural, so write the endpoints rather than adding terms.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (a telescoping series)

For $k \ge 1$, $\dfrac{1}{k} - \dfrac{1}{k+1} = \dfrac{1}{k(k+1)}$. Consequently

$$\sum_{k=1}^{n}\frac{1}{k(k+1)} = 1 - \frac{1}{n+1} = \frac{n}{n+1}.$$

## Proof

The algebraic identity is a single common-denominator computation:

$$\frac{1}{k} - \frac{1}{k+1} = \frac{(k+1) - k}{k(k+1)} = \frac{1}{k(k+1)}.$$

Now write the partial sum with every term in the split form:

$$S_n = \Bigl(1 - \frac12\Bigr) + \Bigl(\frac12 - \frac13\Bigr) + \cdots + \Bigl(\frac1n - \frac{1}{n+1}\Bigr).$$

Each interior fraction appears once with a plus sign and once with a minus sign, so they cancel. Only the first positive term and the last negative term survive: $S_n = 1 - \frac{1}{n+1}$.

## Worked example

**Step 1.** For $n = 4$ the terms are $\frac{1}{1\cdot2}, \frac{1}{2\cdot3}, \frac{1}{3\cdot4}, \frac{1}{4\cdot5}$, that is $\frac12, \frac16, \frac1{12}, \frac1{20}$.

**Step 2.** Sum numerically: $0.5 + 0.166667 + 0.083333 + 0.05 = 0.8$.

**Step 3.** Apply the closed form: $1 - \frac{1}{4+1} = 0.8$.

**Answer.** $\sum_{k=1}^{4}\frac{1}{k(k+1)} = \frac45 = 0.8$.

**Check.** The closed form $\frac{n}{n+1}$ gives $\frac45$ as well, and as $n \to \infty$ the sum approaches $1$, consistent with a positive series whose terms decay like $1/k^2$.

### Common mistake

Leaving the intermediate fractions in the answer, or cancelling the wrong ones. In the split form only $1$ and $-\frac{1}{n+1}$ survive; a common slip is pairing $-\frac12$ with $-\frac12$ and losing the first term, which returns $\frac12 - \frac{1}{n+1}$ instead of $1 - \frac{1}{n+1}$.
