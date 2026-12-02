# Expectation of a Function

**Law of the unconscious statistician:** For a function $g$, the expectation of $g(X)$ is $\sum g(x)p(x)$ in the discrete case and $\int g(x)f(x)\,dx$ in the continuous case, without first finding the distribution of $g(X)$.

## The law of the unconscious statistician

To compute the expectation of a function of $X$ one never needs the distribution of the new variable. Each value of $X$ is weighted by its own probability and transformed by $g$ at the same time. The identity is the reason the second moment, the variance and the moment generating function are all routine sums or integrals of the original variable.

## Worked: the second moment

A discrete variable takes the values zero, one and two with probabilities each proportional to weights two, three and five, so the probabilities are 0.2, 0.3 and 0.5. The second moment is $0 \cdot 0.2 + 1 \cdot 0.3 + 4 \cdot 0.5 = 2.3$. The squares are weighted, not the values, which is exactly what the law prescribes for $g(x) = x^2$.

## Linearity and moments

Expectation is linear: $E[aX + b] = aE[X] + b$ whatever the distribution, and the same holds for sums of random variables even when they are dependent. Linearity is what makes the sample mean an unbiased estimate of the population mean. Higher moments are computed the same way, and the collection of moments, when it exists, pins down many distributions.

## Theorem (expectation of a function of a random variable)

If $X$ has mass function $p$ then $E[g(X)]=\sum_xg(x)p(x)$, and if $X$ has density $f$ then $E[g(X)]=\int g(x)f(x)\,dx$. Expectation is linear: $E[aX+b]=aE[X]+b$.

## Proof

Group the outcomes by the value of $X$: $E[g(X)]=\sum_\omega g(X(\omega))P(\{\omega\})=\sum_xg(x)\sum_{\omega:X(\omega)=x}P(\{\omega\})=\sum_xg(x)p(x)$. In the continuous case the same grouping is carried out with the measure $f(x)dx$. Linearity follows from the sum or integral being linear in $g$, and it holds without any independence assumption.

## Worked example

A fair die is rolled and $X$ is its face. Find $E[X]$ and $E[X^2]$.

**Step 1.** $E[X]=(1+2+3+4+5+6)/6=3.5$.

**Step 2.** $E[X^2]=(1+4+9+16+25+36)/6=91/6=15.1667$.

**Step 3.** $\mathrm{Var}(X)=15.1667-12.25=2.9167$.

**Answer.** $E[X]=3.5$, $E[X^2]=15.1667$, $\mathrm{Var}(X)=2.9167$.

**Check.** The standard deviation is $1.7078$, and the support $[1,6]$ is symmetric about $3.5$, so the mean sits at the centre as it must.

### Common mistake

computing $E[g(X)]$ as $g(E[X])$. Here $g(x)=x^2$ gives $E[X^2]=15.1667$ whereas $(E[X])^2=12.25$, and the gap is exactly the variance.
