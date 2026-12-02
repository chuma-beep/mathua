# Data leakage

Data leakage studies data leakage lets information from the test set influence training and inflates estimates of performance. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Leakage

Leakage starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Contaminated features

Contaminated features carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Train-test separation

Train-test separation interprets the result and checks it against the definition. Compare with a second example and state what the answer means in data leakage.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (leakage makes validation optimistic)

Leakage occurs when information from outside the training fold enters the model, through features computed using the target, preprocessing fitted on all data, or grouped observations split across folds; the symptom is a validation score much higher than the deployment score.

## Proof

The validation estimate is unbiased only if the fitted model is independent of the validation rows. Any dependence, whether through a feature derived from the target, a scaler fitted on the whole dataset, or the same patient appearing in both folds, breaks that independence and the estimate reflects memorisation rather than generalisation.

## Worked example

**Step 1.** A feature recording whether a loan was approved after the fact.
**Step 2.** The model achieves $0.99$ validation accuracy using it.
**Step 3.** At deployment the feature is unavailable and accuracy collapses to the base rate.

**Answer.** validation $0.99$, deployment near the prevalence.

**Check.** The feature is a consequence of the label, so the model learned the labelling process rather than a predictive relationship.

### Common mistake

splitting randomly when observations are repeated measures of the same subject; the identity of the subject then leaks across folds.
