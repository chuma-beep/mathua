# The Confusion Matrix

**Confusion matrix:** For a binary classifier the four counts are true positives TP, false positives FP, false negatives FN and true negatives TN. Every common classification metric is an arithmetic combination of these four cells.

## Four counts behind every metric

The rows of the matrix are the actual classes and the columns are the predicted classes. A case is on the diagonal when the prediction is correct. Accuracy is $(TP+TN)/\text{total}$, precision is $TP/(TP+FP)$, recall is $TP/(TP+FN)$, and the false positive rate is $FP/(FP+TN)$.

## Worked: reading the cells

Take $TP = 8$, $FP = 2$, $FN = 3$ and $TN = 7$.

1. Actual positives are $TP + FN = 11$, and actual negatives are $FP + TN = 9$.
2. Predicted positives are $TP + FP = 10$, and the total is $8 + 2 + 3 + 7 = 20$.
3. Correct predictions are $TP + TN = 15$, so accuracy is $15/20 = 0.75$.

## From cells to precision and recall

Precision uses the predicted-positive column, $8/(8+2) = 0.8$, while recall uses the actual-positive row, $8/(8+3) \approx 0.73$. Both are read from the same table, which is why quoting one without the other hides the trade the classifier made.

## Theorem (the confusion matrix organises the four outcomes)

For binary classification the counts are true positives, false positives, false negatives and true negatives; every scalar metric is a function of these four numbers, and the matrix makes the class balance visible.

## Proof

Each prediction falls into exactly one cell, determined by the true label and the predicted label, so the four counts sum to the sample size. Any metric that depends only on these counts is therefore invariant to which particular examples fell where, which is what makes the matrix a sufficient summary for thresholded classification.

## Worked example

**Step 1.** 1000 examples: TP 40, FP 10, FN 20, TN 930.
**Step 2.** The matrix is $\begin{pmatrix}40&20\\10&930\end{pmatrix}$ with rows true positive and negative.
**Step 3.** Accuracy $(40+930)/1000=0.97$.

**Answer.** accuracy $0.97$ on a dataset with $6\%$ positives.

**Check.** Predicting all negative would give $0.95$ accuracy while catching nothing, which the matrix shows immediately as TP $=0$.

### Common mistake

quoting accuracy alone on an imbalanced problem; the matrix reveals the failure that accuracy hides.
