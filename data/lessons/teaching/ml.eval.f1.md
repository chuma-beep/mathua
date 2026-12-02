# The F1 Score

**F1 score:** $F_1 = 2PR/(P+R)$, the harmonic mean of precision $P$ and recall $R$. It is high only when both are high, so it summarises a classifier that must catch positives without flooding the positive predictions with false ones.

## The harmonic mean of precision and recall

The ordinary mean would let a large precision compensate for a tiny recall: precision 1 with recall 0 has mean 0.5. The harmonic mean punishes imbalance, giving $2 \cdot 1 \cdot 0/(1+0) = 0$. When $P$ and $R$ are equal, F1 equals their common value.

## Worked: two exact F1 values

1. $P = 0.6$ and $R = 0.6$: $F_1 = 2(0.36)/1.2 = 0.6$.
2. $P = 1$ and $R = 0.6$: $F_1 = 2(0.6)/1.6 = 0.75$.
3. $P = 0.9$ and $R = 0.9$: $F_1 = 0.9$.

The second case shows the price of perfect precision on six tenths recall: F1 lands between the two rather than near 1.

## When F1 is the wrong summary

F1 weights precision and recall equally, which is a choice about costs rather than a property of the classifier. If a false negative is far worse than a false positive, recall should carry more weight, and the F-beta score does that. On balanced data where both errors cost the same, accuracy is easier to interpret.

## Theorem (F1 is the harmonic mean of precision and recall)

$F_1=\frac{2PR}{P+R}$, which equals $\frac{2TP}{2TP+FP+FN}$; it is at most the arithmetic mean and is dominated by the smaller of the two, so it cannot be inflated by optimising one side alone.

## Proof

The harmonic mean of $P$ and $R$ is $2PR/(P+R)$; substituting $P=TP/(TP+FP)$ and $R=TP/(TP+FN)$ and clearing denominators gives the count form. The harmonic mean is at most the arithmetic mean by the AM-GM inequality applied to the reciprocals, with equality only when $P=R$.

## Worked example

**Step 1.** $P=0.8$, $R=0.667$.
**Step 2.** $F_1=2(0.8)(0.667)/(1.467)=1.0667/1.467=0.727$.
**Step 3.** Count form: $2(40)/(80+10+20)=80/110=0.727$.

**Answer.** $F_1=0.727$.

**Check.** Both formulas agree, and the value lies between the two inputs, closer to the smaller.

### Common mistake

using the arithmetic mean and reporting it as F1; the arithmetic mean of 0.9 and 0.1 is 0.5 while the harmonic mean is 0.18.
