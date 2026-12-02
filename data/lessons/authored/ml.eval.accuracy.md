# Accuracy

## The fraction correct

Accuracy is the fraction of predictions the model got right:

\[
\frac{\text{true positives} + \text{true negatives}}{\text{all cases}}.
\]

With 40 true positives, 50 true negatives and 10 errors of each kind, the accuracy is 90 over 110, which is about 82 percent.

It is the first metric to compute and rarely the one to decide on.

## What accuracy hides

Accuracy treats the two kinds of error as equally costly, which is usually false. A test for a rare disease that always says no is very accurate and completely useless, because the errors it makes are all in the class that matters.

The same arithmetic problem appears whenever the classes are unbalanced: the majority class dominates the count, so a model that ignores the minority can still score well.

## When accuracy is the wrong metric

Accuracy is the right summary when the classes are balanced and the two errors cost about the same, which is the case in many well-posed classification problems and almost none of the interesting ones.

When they are not, precision and recall separate the two error types and let the trade be chosen deliberately rather than by default.

## Theorem (accuracy is the wrong summary under imbalance)

$\mathrm{accuracy}=\frac{TP+TN}{N}$; for a classifier that always predicts the majority class it equals the majority prevalence, so on data with $1\%$ positives a trivial rule already scores $0.99$.

## Proof

Counting the correct predictions and dividing by the total gives the formula. If the rule always predicts the negative class, every negative is correct and every positive is wrong, so the accuracy is exactly the fraction of negatives in the data, independent of any modelling.

## Worked example

**Step 1.** $1\%$ positives among $10{,}000$ examples, so 100 positives.
**Step 2.** Always-negative gives $9900$ correct, accuracy $0.99$.
**Step 3.** A model with $80\%$ recall and $20\%$ precision has TP 80, FN 20, FP 320, TN 9580, so accuracy $9660/10000=0.966$.

**Answer.** always-negative scores $0.99$, the useful model $0.966$.

**Check.** The metric ranks the useless rule above the useful one, which is why class-balanced metrics are needed.

### Common mistake

optimising accuracy on imbalanced data; the gradient pushes every prediction to the majority class.
