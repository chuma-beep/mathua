# Jensen's inequality for integrals

## Convexity and averages

Convexity says the graph lies below its chords, so the midpoint value is at most the average of the endpoint values: \(f((a+b)/2) \le (f(a)+f(b))/2\). For \(f(x) = x^2\) with endpoints 0 and 2 the left side is 1 and the right side is 2.

## The integral form

The integral form replaces the midpoint by the mean: \(f\left(\frac{1}{b-a}\int_a^b g\right) \le \frac{1}{b-a}\int_a^b f(g)\). On the interval from 0 to 2 with \(g(x) = x\) the mean is 1, so the left side is 1 while the right side is \(4/3 \approx 1.333\).

## The gap for a square

The gap for a square is the variance. On the interval from 0 to 2 the mean of \(x^2\) is \(4/3\) and the square of the mean is 1, so the gap is \(1/3\). That matches the uniform variance \((b-a)^2/12 = 4/12 = 1/3\). The gap vanishes only when the variable is constant.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Check Jensen's inequality for $f(x)=e^x$ on $[0,1]$ with $g(x)=x$.

The mean of $g$ is $\mu=1/2$. The left side is $f(\mu)=e^{1/2}\approx 1.6487$. The right side is

$$\int_0^1 e^x\,dx=e-1\approx 1.7183.$$

The inequality holds with a gap of about $0.0696$. The gap is the average of the vertical distance between the convex exponential and its tangent line at $1/2$.

## Derivation

Convexity gives a supporting line at every interior point. At $\mu$,

$$f(x)\ge f(\mu)+f'(\mu)(x-\mu)$$

for every $x$ in the interval. Replace $x$ by $g(t)$ and integrate over $[a,b]$:

$$\int_a^b f(g(t))\,dt\ge (b-a)f(\mu)+f'(\mu)\int_a^b(g(t)-\mu)\,dt.$$

By the definition of $\mu$ the last integral is zero, so

$$\frac{1}{b-a}\int_a^b f(g(t))\,dt\ge f(\mu)=f\left(\frac{1}{b-a}\int_a^b g(t)\,dt\right).$$

When $f$ is strictly convex, equality holds only if $g$ is constant almost everywhere, since the supporting line touches the graph only at $\mu$. The proof also shows why the gap is second order: near $\mu$ the difference is approximately $\frac12 f''(\mu)$ times the variance of $g$.
