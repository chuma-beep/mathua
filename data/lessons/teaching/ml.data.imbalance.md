# Class Imbalance

**Class imbalance:** The classes occur at very different frequencies, so a model can score well by always predicting the majority. Accuracy hides this; precision, recall and the confusion matrix expose it.

## Why accuracy hides the minority

With 990 negatives and 10 positives, always predicting negative is 99 percent accurate and catches none of the positives. The error that matters is concentrated in the 10 cases the average ignores, so a single number cannot describe the classifier.

## Worked: a 99 percent majority classifier

1. The always-negative model is right on 990 cases and wrong on 10.
2. Accuracy is $990/1000 = 0.99$.
3. Recall on the positive class is $0/10 = 0$, and precision is undefined because the model never predicts positive.

## Resampling and class weights

Oversampling the minority, undersampling the majority, or weighting the loss by inverse class frequency all change what the model optimises. Resampling changes the data and can overfit duplicated minority points; class weights keep the data and change the cost. Either way, evaluate on the original distribution, not the resampled one.

## Theorem (resampling changes the effective decision threshold)

Oversampling the minority class or weighting its loss by $w$ is equivalent, for a fixed model class, to shifting the decision threshold: the weighted Bayes rule compares $wp(x\mid1)\pi_1$ with $(1-p(x\mid1))\pi_0$, so the boundary moves toward the majority class.

## Proof

The weighted objective multiplies the minority term by $w$, so the classifier minimising it treats a minority error as $w$ times more costly. The optimal rule for the weighted problem is the unweighted rule with the prior $\pi_1$ replaced by $w\pi_1$ renormalised, which by the Neyman-Pearson argument is a threshold shift. Resampling achieves the same effect empirically by changing the class frequencies.

## Worked example

**Step 1.** Prevalence $1\%$, weights $1$ and $99$ so the classes contribute equally.
**Step 2.** The effective prior becomes $0.5$.
**Step 3.** The threshold that was $0.99$ under the true prior moves to $0.5$.

**Answer.** threshold moves from $0.99$ to $0.5$.

**Check.** At threshold $0.5$ many more examples are flagged positive, which raises recall and lowers precision, exactly as the weighting intends.

### Common mistake

resampling the training set and then evaluating on a resampled test set; the reported precision no longer reflects deployment.
