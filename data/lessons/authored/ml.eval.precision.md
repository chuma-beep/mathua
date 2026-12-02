# Precision

## Of the positives predicted

Precision is the fraction of the cases the model called positive that really are positive:

\[
\frac{\text{true positives}}{\text{true positives} + \text{false positives}}.
\]

With 60 true positives and 20 false positives it is 60 over 80, which is 75 percent.

## The cost it measures

Precision answers how much a positive prediction can be trusted. It is the metric to report when a false positive is expensive: a spam filter that discards real mail, a fraud flag that freezes a legitimate account, a medical test that leads to an unnecessary procedure.

A model can raise precision by predicting positive only when it is very sure, which is exactly what lowers recall.

## Trading against recall

Precision and recall move in opposite directions as the decision threshold moves, and the choice between them is a statement about which error costs more rather than a property of the model.

The trade is summarised by the F1 score, the harmonic mean of the two, which is high only when both are high. Quoting one without the other is the most common way a classification result is made to look better than it is.

## Theorem (precision measures the purity of positive predictions)

$\mathrm{precision}=\frac{TP}{TP+FP}$: of the examples flagged positive, the fraction that are positive. It is undefined when nothing is flagged, and it can always be raised by predicting positive more conservatively.

## Proof

The denominator counts all positive predictions, each either correct or not, so the ratio is the empirical probability that a flagged example is genuinely positive. Raising the threshold removes borderline positives, which typically removes more false positives than true ones, increasing the ratio at the cost of recall.

## Worked example

**Step 1.** Threshold 0.5 gives TP 40, FP 10: precision $40/50=0.8$.
**Step 2.** Raising the threshold to 0.8 gives TP 25, FP 2: precision $25/27=0.926$.
**Step 3.** Recall falls from $40/60=0.667$ to $25/60=0.417$.

**Answer.** precision $0.8$ at threshold 0.5 and $0.926$ at 0.8.

**Check.** The trade is explicit: 15 true positives lost to remove 8 false positives, which is usually a bad exchange but improves the ratio.

### Common mistake

reporting precision without the threshold; precision is a curve indexed by the operating point, not a single property of the model.
