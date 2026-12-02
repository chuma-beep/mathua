# Fairness metrics

Fairness metrics compare model behaviour across groups. Different definitions cannot all hold at once when base rates differ.

## Demographic parity

The positive rate must be equal across groups. The difference is the largest gap between those rates.

## Equalised odds

True positive and false positive rates must match across groups. This is stricter than parity because it conditions on the true label.

## The trade-off

An imperfect predictor cannot satisfy every fairness definition simultaneously. Choosing one is a policy decision, not a mathematical one.

To check your understanding, compare positive rates, match true positive rates and name the conflict.

Fairness is a family of constraints, and the choice among them is explicit.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (fairness criteria conflict when base rates differ)

Demographic parity requires $P(\hat Y=1\mid A=0)=P(\hat Y=1\mid A=1)$; equalised odds requires equal true and false positive rates across groups. When the base rates $P(Y=1\mid A)$ differ, no classifier except a perfect one can satisfy both.

## Proof

Under equalised odds the positive rate in each group is the base rate times the true positive rate plus one minus the base rate times the false positive rate. Equal positive rates across groups then force a linear relation between the two rates and the base rates; if the base rates differ, satisfying the relation with a nontrivial classifier requires the error rates to differ in compensation, which conflicts with demographic parity.

## Worked example

**Step 1.** Group A has base rate $0.2$, group B has $0.5$.
**Step 2.** With true positive rate $0.8$ and false positive rate $0.1$, the positive rates are $0.24$ and $0.45$.
**Step 3.** Demographic parity would require both to be equal, forcing different error rates.

**Answer.** positive rates $0.24$ and $0.45$ under equalised odds.

**Check.** Setting both positive rates to $0.35$ requires changing the error rates, which is the trade the impossibility theorem describes.

### Common mistake

claiming a model is fair because it does not use the protected attribute; proxies in the features can reproduce the disparity.
