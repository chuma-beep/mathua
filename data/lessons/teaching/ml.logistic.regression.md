# Logistic Regression

**Logistic regression:** Model the probability of a binary label as $\sigma(w \cdot x + b)$, where $\sigma$ is the sigmoid. The linear score decides the direction and the sigmoid turns it into a probability, so the model is a linear classifier with a probabilistic output.

## A linear score turned into a probability

Training chooses $w$ and $b$ to make the observed labels likely, which is the same as minimising cross-entropy. The model is not a regression on the label itself: fitting a line to 0/1 targets with squared error gives predictions outside the unit interval, while the sigmoid keeps them inside it.

## Worked: classifying at the 0.5 threshold

1. A point has score $w \cdot x + b = 2$.
2. The sigmoid gives $\sigma(2) \approx 0.88$, above the threshold.
3. So the point is classified positive; a score of $-2$ gives about 0.12 and the negative class.

The threshold 0.5 is the score zero, because $\sigma(0) = 0.5$.

## Why the boundary stays linear

The predicted class flips exactly where $\sigma(w \cdot x + b) = 0.5$, which is where $w \cdot x + b = 0$: a hyperplane. The probability is nonlinear in the inputs, but the decision boundary is not, which is why logistic regression is called a linear classifier.

## Theorem (logistic regression is a linear model in the log-odds)

With $p(x)=\sigma(w^{\mathsf T}x+b)$ and $\sigma(z)=1/(1+e^{-z})$, the negative log-likelihood is convex in $(w,b)$ and its gradient is $\sum_i(p_i-y_i)x_i$; there is no closed-form solution, so it is fitted iteratively.

## Proof

The log-odds are $\log\frac{p}{1-p}=w^{\mathsf T}x+b$, so the model is linear in the logit. The Hessian of the negative log-likelihood is $\sum_ip_i(1-p_i)x_ix_i^{\mathsf T}$, a sum of positive semidefinite rank-one matrices, hence positive semidefinite, which gives convexity and a unique optimum when the design has full rank.

## Worked example

**Step 1.** One feature, $w=2$, $b=-1$; predict at $x=1$.
**Step 2.** $z=1$, $p=0.7311$.
**Step 3.** At $x=0$: $z=-1$, $p=0.2689$.

**Answer.** $p=0.7311$ at $x=1$ and $0.2689$ at $x=0$.

**Check.** The decision boundary where $p=0.5$ is $z=0$, that is $x=0.5$, and the probabilities are symmetric about it.

### Common mistake

fitting by least squares on the labels and calling it logistic regression; that gives a linear probability model whose outputs leave $[0,1]$.
