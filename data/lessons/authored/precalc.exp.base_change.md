# Changing the logarithm base

A logarithm in one base can be rewritten in another base by dividing two logarithms of the same new base. This makes any logarithm computable from natural or common logarithms.

## The formula

The logarithm of x in base b equals the logarithm of x in base c divided by the logarithm of b in base c.

## Choosing a base

Base ten suits hand calculation and base e suits calculus, so the choice is a convenience rather than a mathematical difference.

## Check by exponentiating

Raising the base to the computed value recovers the argument, which verifies the conversion.

To check your understanding, write the quotient, pick ten for arithmetic and raise the base.

The base of the answer becomes the argument of the denominator.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (change of base)

For $a,b>0$ with $a,b\neq1$ and any $x>0$, $\log_a x=\dfrac{\log_b x}{\log_b a}$. In particular $\log_a x=\dfrac{\ln x}{\ln a}$, and $\log_a b=\dfrac{1}{\log_b a}$.

## Proof

Let $y=\log_a x$, so $a^y=x$. Apply $\log_b$ to both sides: $y\log_b a=\log_b x$, using the power rule. Since $\log_b a\neq0$, divide to obtain $y=\log_b x/\log_b a$. Taking $b=a$ and $x=b$ in the same formula gives $\log_a b=1/\log_b a$.

## Worked example

Evaluate $\log_5 17$ using natural logarithms and check the answer by exponentiation.

**Step 1.** $\log_5 17=\ln 17/\ln 5$.

**Step 2.** $\ln 17=2.833213$ and $\ln 5=1.609438$.

**Step 3.** The quotient is $1.760374$.

**Step 4.** Check: $5^{1.760374}=e^{1.760374\cdot1.609438}=e^{2.833213}=17.000$.

**Answer.** $\log_5 17\approx1.7604$.

**Check.** $5^{1.7604}=17$, and also $\log_{17}5=1/1.7604=0.5680$.

### Common mistake

Dividing by $\log_b x$ instead of $\log_b a$, giving $\ln5/\ln17=0.568$ for $\log_5 17$. The base you are converting from belongs in the denominator.
