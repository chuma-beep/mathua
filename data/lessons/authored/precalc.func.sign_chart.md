# Sign charts for functions

A sign chart records where a function is positive, negative or zero. It turns an inequality into a sequence of test intervals separated by zeros and undefined points.

## Critical inputs

Zeros make the function equal to zero and undefined points break the chart. Together they are the only places the sign can change.

## Test values

Choose one input inside each interval and evaluate the sign there. The sign is constant on the whole interval.

## Reading the chart

A plus interval satisfies a greater-than inequality and a minus interval satisfies a less-than inequality. Endpoints are included only when the inequality is not strict.

To check your understanding, find zeros, pick one input per interval and choose plus or minus.

The chart answers an inequality without graphing the function.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sign is constant between consecutive critical points)

Let $h=p/q$ be a quotient of polynomials. On every interval between consecutive zeros and poles of $h$, the sign of $h$ is constant, and it changes sign at a critical point exactly when the multiplicity of that factor is odd.

## Proof

Factor $h$ into a constant times a product of powers of $(x-c_i)$ with integer exponents, positive for zeros and negative for poles. On an interval containing no $c_i$, each factor keeps a fixed sign, so the product does too. Crossing $c_i$ flips the sign of $(x-c_i)^{m_i}$ only when $m_i$ is odd; an even power keeps its sign.

## Worked example

**Step 1.** Take $h(x)=\dfrac{(x-1)(x+2)}{x-3}$ with critical points $-2$, $1$, $3$.

**Step 2.** Test one point per interval, keeping the signs of each factor separate.

**Step 3.** At $x=-3$: $(-)(-)/(-)=-$.

**Step 4.** At $x=0$: $(-)(+)/(-)=+$.

**Step 5.** At $x=2$: $(+)(+)/(-)=-$.

**Step 6.** At $x=4$: $(+)(+)/(+)=+$.

**Answer.** The sign pattern is $-,\,+,\,-,\,+$ on $(-\infty,-2)$, $(-2,1)$, $(1,3)$ and $(3,\infty)$.

**Check.** Every factor is linear with multiplicity one, so the sign flips at each of the three critical points, as observed.

### Common mistake

Evaluating at a critical point and calling the result the sign of the interval. At $x=1$ the function is zero, which says nothing about either neighbouring interval; test an interior point instead.
