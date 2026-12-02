# Average Rate of Change

The average rate of change measures how quickly one quantity changes relative to another over an interval. It is the slope of the secant line through two points on a graph.

## Secant Lines and Average Rate

For a function $f$, the average rate of change from $x=a$ to $x=b$ is the slope of the line through $(a,f(a))$ and $(b,f(b))$.

\[
\text{average rate of change}=\frac{f(b)-f(a)}{b-a}
\]

The line through the two points is a secant line. Unlike a tangent line, it touches the graph twice.

## Computing an Average Rate

For $f(x)=x^2$ on $[1,4]$, the values are $f(1)=1$ and $f(4)=16$. The average rate of change is

\[
\frac{16-1}{4-1}=\frac{15}{3}=5.
\]

The sign matters. A negative result means the function is lower at the right endpoint on average.

## Average Rate as a Bridge to the Derivative

If the interval shrinks toward a single point, the secant line approaches the tangent line. The average rate of change then approaches the instantaneous rate of change, which is the derivative.

Average rates also appear in applications: average velocity is displacement divided by elapsed time, and average cost is total cost divided by the number of items.

## Theorem (the average rate of change is a secant slope)

For a function $f$ defined on $[a,b]$ with $a\ne b$, the average rate of change is
$$\frac{f(b)-f(a)}{b-a},$$
which is exactly the slope of the secant line through $(a,f(a))$ and $(b,f(b))$.

## Proof

The secant line has slope $(y_2-y_1)/(x_2-x_1)$ with $y_1=f(a)$ and $y_2=f(b)$. Substituting gives the displayed quotient, and multiplying both sides by $b-a$ recovers the rise over the run.

## Worked example

**Step 1.** Take $f(x)=x^2$ on $[1,3]$.

**Step 2.** Compute the rise: $f(3)-f(1)=9-1=8$.

**Step 3.** Compute the run: $3-1=2$.

**Step 4.** Divide: $8/2=4$.

**Answer.** The average rate of change is $4$.

**Check.** The secant through $(1,1)$ and $(3,9)$ has slope $(9-1)/(3-1)=4$, and the tangent slope $2x$ equals $4$ at $x=2$, inside the interval.

### Common mistake

Dividing by $a$ instead of by $b-a$. The quotient $f(b)/b=9/3=3$ is not a rate of change; the rate needs the change in the input, not the input itself.
