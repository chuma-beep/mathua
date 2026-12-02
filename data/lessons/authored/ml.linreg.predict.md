# Prediction from a fitted model

## Substituting into the model

Once a model has been fitted, prediction is arithmetic: put the new input into the formula and evaluate. For the line \(\hat{y} = 3x + 2\), the prediction at an input of 4 is 14.

That is the whole computation, and it is the step worth checking first when a model's predictions look wrong, because the fitting is the part that has no obvious error to spot.

## What a prediction is not

A prediction is an estimate of the average outcome at that input, not a promise about any single case. The fitted line says what the model expects, and the spread of the data around it is the uncertainty that the prediction does not contain.

Reporting a prediction without that spread is the most common way a fitted model is over-trusted.

## Extrapolation

A model fitted on one range of inputs says nothing reliable outside it. A line through data from those inputs will happily extend past them, and the further it extends, the less the answer means, because nothing in the fitting constrained the behaviour there.

The check is to compare the new input with the range of the training data before using the prediction, and to say so when it falls outside.

## Theorem (prediction is an inner product with the fitted coefficients)

For a new feature vector $x_*$, the prediction is $\hat y_*=x_*^{\mathsf T}\hat w$, with variance $\sigma^2x_*^{\mathsf T}(X^{\mathsf T}X)^{-1}x_*$ under homoscedastic Gaussian noise, so predictions far from the data cloud carry larger uncertainty.

## Proof

The fitted coefficients are linear in $y$, so the prediction is $\hat y_*=x_*^{\mathsf T}(X^{\mathsf T}X)^{-1}X^{\mathsf T}y$, a linear combination of independent noise terms with weights $x_*^{\mathsf T}(X^{\mathsf T}X)^{-1}x_i$. Summing the squared weights times $\sigma^2$ gives the variance, which grows with the Mahalanobis distance of $x_*$ from the design.

## Worked example

**Step 1.** Fit $a+bx$ to $(0,1),(1,2),(2,4)$ giving $a=0.8333$, $b=1.5$.
**Step 2.** Predict at $x=3$: $0.8333+4.5=5.3333$.
**Step 3.** The noise variance estimate is $s^2=0.0833$ over one degree of freedom, so the standard error at $x=3$ is $\sqrt{0.0833(1/3+(3-1)^2/2)}=0.408$.

**Answer.** $\hat y(3)=5.3333$ with standard error $0.408$.

**Check.** The variance term grows with $(x-1)^2$, so the interval at $x=3$ is wider than at the sample mean $x=1$, where the standard error is $0.167$.

### Common mistake

reporting a prediction interval for the mean response as if it were a prediction interval for a new observation; the latter adds $\sigma^2$.
