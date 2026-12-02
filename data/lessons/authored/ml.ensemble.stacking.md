# Stacking ensembles

## Base models

A stacking ensemble trains several base models and combines their predictions with a meta-model. The base models should make different kinds of errors so the combination adds information.

The meta-model is trained on out-of-fold predictions. Training it on predictions the base models saw during fitting would leak information.

## Meta-features

The meta-features are the base predictions. A linear meta-model combines them with weights and a bias. The weighted sum is the meta-prediction.

The meta-weights measure how much each base model contributes. A large positive weight means the base prediction is useful in the combination.

## Comparing models

A stacking ensemble is useful when it predicts better than the best base model. Compare absolute errors on held-out data, not on the training data.

A more complex ensemble is not automatically better. If the meta-model overfits, a simple base model can win.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (stacking learns the combination from out-of-fold predictions)

A meta-learner is trained on the base models' out-of-fold predictions, so that each training row's meta-features come from a model that did not see that row; using in-sample predictions instead leaks the target and makes the meta-learner overweight the overfitted base models.

## Proof

For each fold, the base models are fitted on the other folds and predict the held-out one, giving a prediction for every training row that is honest about that row. The meta-learner then learns on these predictions, and its performance estimates transfer to new data. In-sample predictions are systematically too good for flexible models, so the meta-learner's weights are biased toward them.

## Worked example

**Step 1.** Two base models with out-of-fold accuracies $0.80$ and $0.75$.
**Step 2.** The meta-learner learns weights $0.7$ and $0.3$ from the out-of-fold predictions.
**Step 3.** Stacked accuracy on held-out data is $0.83$, against $0.81$ for the best base model.

**Answer.** stacked accuracy $0.83$.

**Check.** The weights sum to one, so the ensemble is a convex combination and cannot be worse than the better base model on every example, though it can be on average if the weights are estimated poorly.

### Common mistake

training the meta-learner on the same folds used to fit the base models; the stacking then inherits their overfitting.
