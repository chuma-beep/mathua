# Logarithmic regression

Logarithmic regression fits a model \(y = a + b \ln x\) to data that grow quickly at first and then level off. The output is linear in the logarithm of the input, so a plot against \(\ln x\) is a straight line.

## The coefficient of the logarithm

The coefficient \(b\) is the change in \(y\) for each one-unit increase in \(\ln x\). A positive \(b\) means the output still grows, but more and more slowly.

If \(x\) is multiplied by \(e\), then \(\ln x\) increases by one, so the fitted value increases by \(b\). That is the natural unit for this model.

For the points \((1, 2)\), \((e, 5)\) and \((e^2, 8)\), the values rise by 3 for each unit of \(\ln x\). The coefficient is \(b = 3\).

## The intercept

The intercept \(a\) is the fitted value when \(\ln x = 0\), which happens at \(x = 1\). It is not the value at \(x = 0\), because the logarithm is undefined there.

The intercept sets the height of the curve. Changing \(a\) shifts the whole fitted line up or down without changing its slope.

In the example, the point at \(x = 1\) has \(y = 2\), so \(a = 2\). The model is \(y = 2 + 3 \ln x\).

## A predicted value

Prediction substitutes the new input into the logarithm and then applies the linear rule. For an input of the form \(e^{k}\), the logarithm is simply \(k\).

For \(y = 2 + 3 \ln x\), the prediction at \(x = e^{3}\) is \(2 + 3 \times 3 = 11\). At \(x = e\) it is 5, which matches the second data point.

The model is defined only for positive inputs. A logarithmic regression therefore cannot describe a trend through zero or through negative values, and that restriction belongs to the model rather than to the fitting procedure.

## Theorem (fitting a logarithmic model)

For $y=a+b\ln x$ with $x>0$, the parameters come from a straight-line fit of $y$ against $u=\ln x$: $b$ is the slope in $u$ and $a$ the intercept.

## Proof

The model is affine in $u=\ln x$, so the least-squares line formulas apply with $u_i$ in place of $x_i$. Since $\ln$ is a one-to-one map of $(0,\infty)$ onto $\mathbb R$, distinct $x$ give distinct $u$ and no information is lost.

## Worked example

Fit $y=a+b\ln x$ to $(1,3)$ and $(e,5)$.

**Step 1.** $u$-values: $0$ and $1$.

**Step 2.** Slope $b=(5-3)/(1-0)=2$.

**Step 3.** Intercept $a=3$ since $y=3$ when $u=0$.

**Answer.** $y=3+2\ln x$.

**Check.** At $x=e$: $3+2=5$; at $x=1$: $3$.

### Common mistake

Treating the model as exponential, $y=ab^x$; the logarithm is of the input here, not applied to the output.
