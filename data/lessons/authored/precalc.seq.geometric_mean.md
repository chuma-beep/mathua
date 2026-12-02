# Geometric means

A geometric mean between two numbers is the middle term that makes the three numbers a geometric sequence. Its square equals the product of the endpoints.

## The mean

The geometric mean of a and b is the positive square root of their product, which lies between them when both are positive.

## Several means

Inserting k geometric means between two terms requires a common ratio whose power matches the number of steps.

## Growth averages

The geometric mean is the correct average for growth factors, because successive factors multiply rather than add.

To check your understanding, multiply the endpoints, count the gaps and multiply the factors.

Use a geometric mean for ratios and an arithmetic mean for differences.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (geometric mean and average growth rate)

For positive $a, b$, the geometric mean $\sqrt{ab}$ satisfies $\sqrt{ab} \le \frac{a+b}{2}$, with equality exactly when $a = b$. If a quantity grows from $V_0$ to $V_n$ over $n$ equal periods, the constant per-period factor is $\left(\frac{V_n}{V_0}\right)^{1/n}$ and the constant rate is $\left(\frac{V_n}{V_0}\right)^{1/n} - 1$.

## Proof

The inequality follows from $(\sqrt a - \sqrt b)^2 \ge 0$, which expands to $a - 2\sqrt{ab} + b \ge 0$; equality forces $\sqrt a = \sqrt b$. For the growth statement, a constant factor $g$ applied $n$ times gives $V_n = V_0 g^n$, so $g^n = V_n/V_0$ and $g = (V_n/V_0)^{1/n}$ because both sides are positive.

## Worked example

**Step 1.** A fund is worth $100$ at the start and $400$ after four years.

**Step 2.** The overall factor is $\frac{400}{100} = 4$, so the yearly factor is $4^{1/4} = \sqrt2 \approx 1.41421$.

**Step 3.** The constant annual rate is $\sqrt2 - 1 \approx 0.41421$, that is about $41.42\%$ per year.

**Answer.** The equivalent constant growth rate is $41.42\%$ per year.

**Check.** $100\cdot(\sqrt2)^4 = 100\cdot 4 = 400$. By contrast the arithmetic mean of the observed yearly rates can differ sharply: growth of $100\%$ then a fall of $50\%$ returns to the start, so the arithmetic mean rate $25\%$ describes no actual trend.

### Common mistake

Averaging percentage changes arithmetically. Three years of growth $+50\%$, $+50\%$, $-50\%$ multiply the value by $1.5\cdot1.5\cdot0.5 = 1.125$, an average factor of $1.125^{1/3} \approx 1.0400$, that is $4.0\%$ per year, not the arithmetic average $16.7\%$ of the three rates.
