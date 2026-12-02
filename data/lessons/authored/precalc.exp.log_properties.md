# The laws of logarithms

Logarithms turn products into sums, quotients into differences and powers into factors. These three rules are the reason logarithms simplify exponential equations.

## Product and quotient

The log of a product is the sum of the logs and the log of a quotient is the difference, both in the same base.

## Power rule

An exponent inside the logarithm moves to the front as a multiplier, which is what allows an unknown exponent to be isolated.

## Validity

Every argument must stay positive. Combining logs can hide a domain restriction that the original expression had.

To check your understanding, split a product, move the exponent and require positive arguments.

Expand before solving and condense only after checking the domains.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (laws of logarithms)

For $b>0$, $b\neq1$ and positive $x,y$: $\log_b(xy)=\log_b x+\log_b y$, $\log_b(x/y)=\log_b x-\log_b y$, and $\log_b(x^p)=p\log_b x$ for every real $p$.

## Proof

Write $x=b^u$ and $y=b^v$, that is $u=\log_b x$ and $v=\log_b y$. Then $xy=b^{u+v}$, and applying $\log_b$ to both sides gives $\log_b(xy)=u+v$. Similarly $x/y=b^{u-v}$ gives the quotient rule, and $(b^u)^p=b^{up}$ gives the power rule. Each identity is an exponent law translated by the inverse function $\log_b$.

## Worked example

Simplify $\log_2 48-\log_2 3$ and expand $\ln\dfrac{e^3x^2}{y}$.

**Step 1.** Quotient rule: $\log_2 48-\log_2 3=\log_2 16$.

**Step 2.** $16=2^4$, so the value is 4.

**Step 3.** Expand the second: $\ln e^3+\ln x^2-\ln y$.

**Step 4.** Power rule and $\ln e^3=3$: $3+2\ln x-\ln y$.

**Answer.** 4, and $3+2\ln x-\ln y$.

**Check.** $48/3=16=2^4$; and for $x=1$, $y=e$, the expansion gives $3+0-1=2$, while the original is $\ln(e^3/e)=\ln e^2=2$.

### Common mistake

Writing $\log_b(x+y)=\log_b x+\log_b y$. Taking $b=10$, $x=y=1$ gives $\log 2\approx0.301$ on the left and $0+0=0$ on the right. The product rule applies to products only.
