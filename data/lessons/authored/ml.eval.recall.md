# Recall

## Of the positives that exist

Recall is the fraction of the actual positive cases that the model found:

\[
\frac{\text{true positives}}{\text{true positives} + \text{false negatives}}.
\]

With 40 found and 10 missed the recall is 40 over 50, which is 80 percent.

## The cost it measures

Recall answers how many of the things that mattered were caught. It is the metric to report when a false negative is expensive: a screening test that misses a case, a safety check that passes a fault, a search that returns nothing relevant.

A model can raise recall by predicting positive more often, which is exactly what lowers precision.

## The two together

Precision and recall are two views of the same confusion matrix, and neither alone describes a classifier. Reporting the pair, or the F1 score that combines them, is what keeps a result comparable between models and honest about the trade made.

The threshold that balances them is chosen from the costs of the two errors, which is a decision about the application rather than about the model, and it is worth stating explicitly when a result is reported.

## Theorem (recall measures coverage of the positive class)

$\mathrm{recall}=\frac{TP}{TP+FN}$, the fraction of actual positives that were found; it is monotone decreasing in the decision threshold and is maximised by predicting everything positive.

## Proof

The denominator is fixed by the data, so recall changes only through TP. Lowering the threshold can only add positive predictions, so TP is nondecreasing and recall is monotone in that direction. At threshold zero every example is positive and recall is 1, with precision equal to the prevalence.

## Worked example

**Step 1.** 60 positives, threshold 0.5 finds 40: recall $0.667$.
**Step 2.** Threshold 0.3 finds 52: recall $0.867$.
**Step 3.** At threshold 0 recall is 1 and precision equals the prevalence $0.06$.

**Answer.** recall $0.667$ to $0.867$ as the threshold drops.

**Check.** The cost is 12 extra true positives accompanied by a large number of false positives, dragging precision down.

### Common mistake

quoting recall alone for a screening test; a test that flags everything has perfect recall and no value.
