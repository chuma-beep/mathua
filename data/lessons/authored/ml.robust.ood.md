# Out-of-distribution detection

Out-of-distribution detection flags inputs that do not belong to the training distribution. A score summarises unfamiliarity, and a threshold turns the score into a decision.

## The score

A confidence score, an energy or a distance in feature space can serve. The choice fixes which unfamiliar inputs are detectable.

## The threshold

A threshold trades false alarms against missed detections. Moving it changes both rates in opposite directions.

## The evaluation

AUROC summarises the ranking across all thresholds. It is invariant to the base rate of unfamiliar inputs.

To check your understanding, pick a score, move the threshold and compute AUROC.

OOD detection is a ranking problem with a threshold on top.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (out-of-distribution detection needs a score that separates the two regimes)

An OOD detector assigns a score $s(x)$ and thresholds it; the maximum softmax probability is a common baseline, and detection is evaluated by the AUROC of in-distribution against OOD scores, which equals the probability that a random in-distribution point scores higher than a random OOD point.

## Proof

The AUROC is the Mann-Whitney statistic, so it is threshold-free and measures the ranking quality of the score. The maximum softmax probability is high for in-distribution inputs because the network interpolates there and low elsewhere, but a network can be confidently wrong on OOD inputs, which is why temperature scaling and gradient-based scores are used.

## Worked example

**Step 1.** In-distribution scores $0.9,0.8,0.7$; OOD scores $0.6,0.4,0.2$.
**Step 2.** Every in-distribution score exceeds every OOD score.
**Step 3.** The AUROC is 1.

**Answer.** AUROC 1 for this separated case.

**Check.** If one OOD point scored $0.95$, eight of the nine pairs would still be correctly ordered, giving AUROC $8/9=0.889$.

### Common mistake

tuning the threshold on the OOD test set; the reported detection rate is then optimistic and does not transfer.
