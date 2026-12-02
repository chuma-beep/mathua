# Bernoulli Equations

**Bernoulli equation:** A first-order equation of the form $y' + P(x)y = Q(x)y^n$ with $n$ neither 0 nor 1. The power makes it nonlinear, but the substitution $v = y^{1-n}$ turns it into a first-order linear equation.

## A linear term plus a power

When $n = 0$ the equation is already linear, and when $n = 1$ the two $y$ terms combine into one, so the genuinely nonlinear cases are the other exponents. Dividing by $y^n$ and setting $v = y^{1-n}$ removes the power: the derivative $v'$ is a multiple of $y^{-n}y'$, which is exactly the combination the equation provides.

## Worked: y' + y = y^2

1. Here $n = 2$, so set $v = y^{1-2} = 1/y$.
2. Then $v' = -y'/y^2$, and dividing the equation by $y^2$ gives $-v' + v = 1$, that is $v' - v = -1$.
3. The linear equation has integrating factor $e^{-x}$, so $v = 1 + Ce^x$ and $y = 1/(1 + Ce^x)$.

## Choosing the substitution

The exponent $1-n$ is the only power that makes the transformed equation linear. For $n = 2$ it is $v = 1/y$; for $n = 3$ it is $v = y^{-2}$; for $n = 1/2$ it is $v = y^{1/2}$. After solving for $v$, substitute back and check that no division by zero was introduced.

## Theorem (Bernoulli equations become linear)

For $n\neq0,1$, the substitution $v=y^{1-n}$ turns $y'+Py=Qy^{n}$ into
$$v'+(1-n)Pv=(1-n)Q,$$
a linear equation in $v$; solutions of the original equation are recovered as $y=v^{1/(1-n)}$.

## Proof

Differentiate $v=y^{1-n}$: $v'=(1-n)y^{-n}y'$. Multiplying the Bernoulli equation by $(1-n)y^{-n}$ gives $(1-n)y^{-n}y'+(1-n)Py^{1-n}=(1-n)Q$, which is exactly $v'+(1-n)Pv=(1-n)Q$. Since $y^{1-n}$ is monotone along any solution branch where $y\neq0$, the passage back is legitimate; for $n>0$ the solution $y\equiv0$ is separate.

## Worked example

Solve $y'+y=xy^2$ with $y(0)=\tfrac12$.

**Step 1.** Here $n=2$ and $v=1/y$. Multiplying by $-y^{-2}$ gives $v'-v=-x$.

**Step 2.** With $\mu=e^{-x}$, $(ve^{-x})'=-xe^{-x}$, so $ve^{-x}=e^{-x}(x+1)+C$.

**Step 3.** Hence $v=x+1+Ce^{x}$ and $y=1/(x+1+Ce^{x})$.

**Step 4.** $y(0)=\tfrac12$ gives $1/(1+C)=\tfrac12$, so $C=1$.

**Answer.** $y=1/(x+1+e^{x})$.

**Check.** At $x=0$, $y=\tfrac12$ and $y'=-2/4=-\tfrac12$; then $y'+y=-\tfrac12+\tfrac12=0=xy^2$.

### Common mistake

Using $v=y^{n}$ or forgetting the factor $(1-n)$. The substitution must be $v=y^{1-n}$, which is why the linear coefficient picks up $(1-n)P$.
