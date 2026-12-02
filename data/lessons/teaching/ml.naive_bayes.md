# Naive Bayes classifiers

## Conditional independence

A naive Bayes classifier applies Bayes' rule to the class label and assumes that the features are conditionally independent given the class. The joint likelihood of a feature vector factors into one term per feature.

The assumption is rarely exactly true, but the classifier often works well because the decision only needs the largest posterior rather than a calibrated probability.

## Estimation and smoothing

Class priors come from the observed class frequencies. Feature probabilities come from counts within each class, and a small pseudocount is added so that an unseen value does not force the whole posterior to zero.

With Laplace smoothing, a count of c successes out of n trials over k possible outcomes becomes c plus one divided by n plus k. The smoothed value stays strictly between zero and one.

## Parameter counts

A multinomial model with k classes, d features and v possible values per feature stores k times d times v conditional probabilities, plus the class priors. A Bernoulli model stores two probabilities per feature per class, giving k times the quantity 2d plus one.

Because the parameter count grows linearly in the number of features, naive Bayes remains cheap to train even when the feature dimension is large.

## Theorem (naive Bayes factorises the likelihood across features)

With the conditional independence assumption,
$$P(y\mid x)\propto P(y)\prod_jP(x_j\mid y),$$
so the classifier picks the class maximising the product; the assumption is false in most data yet the decision can still be accurate.

## Proof

Bayes' rule gives $P(y\mid x)=P(y)P(x\mid y)/P(x)$, and the denominator does not depend on $y$ so it does not affect the argmax. The naive assumption replaces $P(x\mid y)$ by the product of the marginals, which turns an exponential estimation problem into one marginal per feature. The posterior ranking can survive even when the probabilities themselves are badly estimated.

## Worked example

**Step 1.** Prior $P(\text{spam})=0.4$; word counts give $P(\text{free}\mid\text{spam})=0.5$, $P(\text{free}\mid\text{ham})=0.1$; other features contribute factors $0.2$ and $0.3$.
**Step 2.** Spam score $0.4\cdot0.5\cdot0.2=0.04$; ham score $0.6\cdot0.1\cdot0.3=0.018$.
**Step 3.** Normalising: $P(\text{spam}\mid x)=0.04/0.058=0.690$.

**Answer.** spam with posterior $0.69$.

**Check.** The unnormalised scores stand in ratio $2.22$ and the posteriors in the same ratio, as the normalisation step preserves it.

### Common mistake

treating the output probability as calibrated; the independence assumption usually makes it overconfident near 0 and 1.
