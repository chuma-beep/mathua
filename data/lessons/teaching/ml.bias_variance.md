# The bias-variance tradeoff

## Decomposing the error

The expected squared prediction error of a learned model splits into three parts: the squared bias of the model family, the variance of the fitted model around its own average, and the irreducible noise in the target.

Bias measures how far the average prediction lies from the truth. Variance measures how much the prediction moves when the training sample changes.

## Model complexity

Simple models tend to have high bias and low variance, while flexible models tend to have low bias and high variance. Moving along that spectrum trades one component against the other.

The best expected error occurs where the sum of squared bias and variance is smallest, which is not necessarily at the most flexible model.

## Averaging reduces variance

If n independent predictions each have variance v, their average has variance v divided by n. Ensembles exploit this effect by combining many models whose errors are not perfectly correlated.

Regularisation also reduces variance by constraining the fitted parameters, at the cost of introducing a small amount of bias.

## Theorem (expected squared error splits into bias, variance and noise)

For a target $y=f(x)+\varepsilon$ with $E[\varepsilon]=0$, $\mathrm{Var}(\varepsilon)=\sigma^2$ and a fitted model $\hat f$,
$$E\bigl[(y-\hat f)^2\bigr]=\sigma^2+\bigl(f-E\hat f\bigr)^2+\mathrm{Var}(\hat f).$$

## Proof

Add and subtract $E\hat f$: $(y-\hat f)=(y-f)+(f-E\hat f)+(E\hat f-\hat f)$. The first term is the noise, independent of the fit, contributing $\sigma^2$. The cross terms vanish because $E[\varepsilon]=0$ and $E[\hat f-E\hat f]=0$, and the remaining two terms give the squared bias and the variance.

## Worked example

**Step 1.** Noise variance $0.1$, bias squared $0.2$, variance $0.3$.
**Step 2.** Expected error $0.1+0.2+0.3=0.6$.
**Step 3.** A more complex model halves the bias to $0.1$ but doubles the variance to $0.6$, giving $0.8$.

**Answer.** $0.6$ for the simpler model, $0.8$ for the more complex one.

**Check.** The optimum trades bias against variance, and here the simpler model wins despite its larger bias.

### Common mistake

attributing all test error to bias, or to variance, without measuring the decomposition; a single test score cannot separate them.
