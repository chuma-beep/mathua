# ROC Curves and Evaluation Metrics

**ROC curve:** For a classifier, plot true positive rate $\text{TPR} = TP/(TP+FN)$ against false positive rate $\text{FPR} = FP/(FP+TN)$ while sweeping the decision threshold from strict to lax. Area under the curve (AUC) summarizes ranking quality in one number.

## Worked: one threshold point

Take a classifier scoring 10 positives and 90 negatives, threshold set so 8 positives and 10 negatives pass:
1. True positives 8, false negatives 2: $\text{TPR} = 8/(8+2) = 0.8$.
2. False positives 10, true negatives 80: $\text{FPR} = 10/(10+80) \approx 0.11$.
3. That threshold contributes the point (0.11, 0.8) to the ROC curve; sweeping all thresholds traces the full curve from (0, 0) to (1, 1).

So each threshold is one trade-off point: stricter cuts both rates, laxer raises both.

## Worked: reading AUC

Take the finished curve with AUC 0.85:
1. AUC equals $P(\text{score(pos)} > \text{score(neg)})$: a random positive outranks a random negative with probability 0.85.
2. AUC 1 means perfect separation, some threshold splits the classes cleanly.
3. AUC 0.5 is the diagonal: no better than random guessing; below 0.5 is worse than random (flip the prediction).

So AUC reads as ranking probability, not accuracy: it ignores threshold choice and rewards ordering positives above negatives.

## When ROC flatters

With 990 negatives and 10 positives, 99 false positives still give $\text{FPR} = 0.1$, the curve looks fine while precision is 10/109, under 10 percent. On imbalanced data read precision-recall curves instead: they expose the false-positive flood that ROC dilutes.

## Theorem (the ROC curve and its area)

Sweeping the threshold traces the curve of true positive rate against false positive rate; its area equals the probability that a randomly chosen positive scores above a randomly chosen negative, so $\mathrm{AUC}=\frac{1}{n_+n_-}\sum_{i\in+}\sum_{j\in-}\mathbb 1[s_i>s_j]$.

## Proof

At a threshold $t$ the point is $(FPR(t),TPR(t))$. As $t$ decreases the curve moves up and right, and the area under it is $\int TPR\,d(FPR)$. Pair counting gives the same number: for each positive-negative pair the positive is counted if its score exceeds the threshold at which the negative enters, which is exactly the condition $s_i>s_j$, and averaging over pairs is the Mann-Whitney statistic.

## Worked example

**Step 1.** Positive scores $0.9,0.6$; negative scores $0.7,0.4$.
**Step 2.** Pairs: $0.9>0.7$, $0.9>0.4$, $0.6>0.4$ correct; $0.6<0.7$ wrong.
**Step 3.** $\mathrm{AUC}=3/4=0.75$.

**Answer.** $\mathrm{AUC}=0.75$.

**Check.** The threshold sweep gives the points $(0,0)$ at $t>0.9$, $(0.5,0.5)$ at $t=0.65$, $(0.5,1)$ at $t=0.5$ and $(1,1)$ below $0.4$; the area under that staircase is $0.5(0.5)+0.5(1)=0.75$.

### Common mistake

reading AUC as accuracy; a model with AUC 0.75 can have any accuracy depending on the threshold chosen.
