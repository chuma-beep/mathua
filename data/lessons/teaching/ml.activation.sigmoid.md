# Sigmoid Activation

**Sigmoid:** The sigmoid is $\sigma(x) = 1/(1+e^{-x})$. It maps the whole real line into the interval $(0, 1)$, is increasing, and equals 0.5 at zero. In a network it turns a linear score into a probability.

## A smooth step from 0 to 1

Unlike the perceptron's step, the sigmoid is differentiable everywhere, so a gradient can pass through it. Its output is never exactly 0 or 1, which keeps logarithms of predictions finite, and it is symmetric about the point $(0, 0.5)$: $\sigma(-x) = 1 - \sigma(x)$.

## Worked: sigma of exact inputs

1. $\sigma(0) = 1/(1+e^0) = 1/2 = 0.5$.
2. $\sigma(\ln 3) = 1/(1+e^{-\ln 3}) = 1/(1 + 1/3) = 3/4 = 0.75$.
3. $\sigma(-\ln 3) = 1/(1 + 3) = 1/4 = 0.25$.

The pair $\ln 3$ and $-\ln 3$ gives probabilities that sum to 1, which is the symmetry above in numbers.

## Why the derivative is small

Differentiating gives $\sigma'(x) = \sigma(x)(1 - \sigma(x))$, whose maximum is $1/4$ at $x = 0$. A chain of sigmoid layers therefore multiplies factors no larger than $1/4$, which is the mechanism behind vanishing gradients in deep networks.

## Theorem (the sigmoid squashes and saturates)

$\sigma(z)=1/(1+e^{-z})$ is increasing, maps to $(0,1)$, has derivative $\sigma(z)(1-\sigma(z))\le\frac14$, and saturates so that $|\sigma'(z)|\le0.1$ once $|z|>2.2$.

## Proof

The derivative follows from the quotient rule: $\sigma'(z)=e^{-z}/(1+e^{-z})^2=\sigma(1-\sigma)$. The maximum of $\sigma(1-\sigma)$ over $\sigma\in(0,1)$ is at $\sigma=1/2$ with value $1/4$. Solving $\sigma(1-\sigma)=0.1$ gives $\sigma\approx0.887$ or $0.113$, corresponding to $z\approx\pm2.2$.

## Worked example

**Step 1.** $z=0$: $\sigma=0.5$, derivative $0.25$.
**Step 2.** $z=2$: $\sigma=0.8808$, derivative $0.105$.
**Step 3.** $z=6$: $\sigma=0.9975$, derivative $0.0025$.

**Answer.** derivatives $0.25$, $0.105$, $0.0025$.

**Check.** The gradient at $z=6$ is a hundredth of its maximum, which is the vanishing-gradient mechanism in a single line.

### Common mistake

using the sigmoid in hidden layers of a deep network and then blaming the loss for slow training; the saturation is the cause.
