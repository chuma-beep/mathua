# Calibration and Reliability Diagrams

**Calibrated:** Predicted confidence matches empirical accuracy: among predictions made with confidence $p$, about fraction $p$ are correct. A reliability diagram bins predictions by confidence and plots accuracy against it, perfect calibration is the diagonal.

## Worked: one ECE computation

Take 200 predictions split into two bins of 100, with gaps $|acc - conf|$ of 0.2 and 0.0:
1. Weight each bin by its share: $100/200 = 0.5$ each.
2. Bin contributions: $0.5\cdot 0.2 = 0.10$ and $0.5\cdot 0.0 = 0$.
3. Expected Calibration Error $\text{ECE} = 0.10 + 0 = 0.10$.

So ECE is a weighted average of diagonal gaps: big confident-wrong bins dominate it.

## Worked: overconfident by twenty points

Take 100 predictions at 80 percent confidence with only 60 correct:
1. Accuracy 0.6 against confidence 0.8: the gap is 0.2, overconfident by twenty points.
2. If this bin holds all the data, $\text{ECE} = 0.2$.
3. Temperature scaling divides logits $z/T$ and tunes $T$ on validation to close the gap, sharpening ($T < 1$) or softening ($T > 1$) without changing the predicted classes.

So miscalibration is fixable post-hoc: rescale confidence, keep decisions, remeasure ECE.

## When calibration misleads

A model predicting the base rate everywhere is perfectly calibrated and perfectly useless, calibration ignores sharpness (resolution between classes). Report ECE beside accuracy and AUC: calibration says whether to trust the numbers, not whether the model discriminates.

## Theorem (calibration means predicted probabilities match observed frequencies)

A classifier is calibrated if among examples assigned probability $p$, the observed positive rate is $p$; the Brier score $\frac1N\sum(p_i-y_i)^2$ decomposes into a reliability term, a resolution term and an irreducible uncertainty, and is minimised in expectation by the true probability.

## Proof

Group the predictions by their probability and write the Brier score as an average over groups of $(p-y)^2$. Expanding around the group mean outcome $\bar y$, the score becomes the group's calibration gap $(p-\bar y)^2$ plus the within-group variance $\bar y(1-\bar y)$; averaging gives the reliability and resolution parts, and the expectation is minimised when $p$ equals the conditional probability in every group.

## Worked example

**Step 1.** 100 predictions of $0.8$, of which 68 are positive.
**Step 2.** The reliability gap is $0.8-0.68=0.12$.
**Step 3.** The Brier score for that bin is $0.8^2(0.32)+0.2^2(0.68)$... computed as the average of $(p-y)^2$: positives contribute $0.04$ each and negatives $0.64$ each, giving $0.32(0.04)+0.68(0.64)=0.448$.

**Answer.** overconfident by $0.12$ in that bin, Brier score $0.448$.

**Check.** A perfectly calibrated predictor at $0.68$ would give $0.68(0.32)^2+0.32(0.68)^2=0.218$, less than half.

### Common mistake

improving calibration by binning the test set and refitting on it, which leaks the test data into the model.
