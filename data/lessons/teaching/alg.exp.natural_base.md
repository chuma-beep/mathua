# The Natural Base e

## Where e Comes From

The number e is approximately 2.71828 and appears whenever growth is compounded continuously. It is the limit of (1 + 1/n)^n as n grows without bound, which is why it describes a quantity that grows at a rate proportional to its current size. Unlike a rounded base such as 2.7, e has the property that the function e^x has slope equal to its value at every point, and that is what makes it the natural base for calculus and for continuous models.

## The Exponential Function

The function f(x) = e^x is always positive, passes through the point (0, 1), and grows quickly to the right while decaying toward zero to the left. Its inverse is the natural logarithm ln x, defined only for positive x. The two statements y = e^x and x = ln y say the same thing, so converting between them is the main skill. For example, ln 1 = 0 because e^0 = 1, and ln e = 1 because e^1 = e.

## Natural Logarithms

To solve an equation such as e^(2x) = 7, take the natural logarithm of both sides and use ln(e^u) = u to obtain 2x = ln 7, so x = (ln 7)/2. Keeping the answer exact is usually better than rounding early. The same idea converts a continuous growth model A = P e^(rt) into a statement about doubling time or about the continuous rate r, and it connects exponential growth to the logarithm rules used elsewhere in algebra.

## Theorem (the number $e$ and continuous growth)

$e=\lim_{n\to\infty}\left(1+\tfrac1n\right)^n\approx2.71828$, and $e^x$ is the unique exponential whose derivative equals itself; continuous growth at rate $k$ is $N_0e^{kt}$.

## Proof

The limit exists because $(1+1/n)^n$ is increasing and bounded above (both provable by the binomial expansion and the comparison with $\sum1/k!$). The derivative computation $\tfrac{d}{dx}e^x=\lim_{h\to0}\tfrac{e^{x+h}-e^x}{h}=e^x\lim_{h\to0}\tfrac{e^h-1}{h}$ shows the derivative is $e^x$ times the constant $\lim(e^h-1)/h$, which is 1 for $e$ as defined.

## Worked example

**Step 1.** $\left(1+\tfrac{1}{1000}\right)^{1000}=2.71692$.
**Step 2.** $e^{0.05}=1.05127$.
**Step 3.** Growth of 5 per cent continuously is slightly more than 5 per cent simple.

**Answer.** $e\approx2.71828$; $e^{0.05}=1.05127$.

**Check.** $1.05$ simple versus $1.05127$ continuous, the difference being the compounding.

### Common mistake

confusing $e^{kt}$ with $1+kt$, which are equal only to first order.
