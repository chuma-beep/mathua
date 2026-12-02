# Gradient boosting

Gradient boosting builds an additive model by fitting each new tree to the residual of the current model.

## Residuals

The residual is the target minus the current prediction. A new weak learner is fitted to that residual. The residual measures the part of the target the current model has not explained.

## Learning rate

The new tree is added with a learning rate. A rate of one half adds half of the fitted residual. A smaller rate takes a shorter step and usually needs more trees.

## The additive model

After several trees the prediction is the base value plus the sum of the scaled tree outputs. The final prediction is therefore an additive combination. The order of the trees matters only through the residuals they fit.

The three sections form one chain: the first names the object, the second carries out the computation and the third reads the result in context.

A complete answer names the relation, substitutes the quantities in the question and states the result in the language of the concept. Where a second computation is available, compare the two results before moving on.

## Theorem (gradient boosting fits each new tree to the negative gradient)

Starting from $F_0$, each stage fits a weak learner $h_m$ to the pseudo-residuals $-\partial L/\partial F$ and updates $F_m=F_{m-1}+\nu h_m$ with shrinkage $\nu\in(0,1]$; for squared loss the pseudo-residual is the ordinary residual.

## Proof

This is functional gradient descent: the negative gradient of the loss with respect to the model's predictions at each training point defines a direction in function space, and the weak learner is the best approximation to that direction within its class. The shrinkage factor limits the step, which trades convergence speed for generalisation by preventing any single tree from dominating.

## Worked example

**Step 1.** Targets $10,20,30$; base model $F_0=20$.
**Step 2.** Residuals $-10,0,10$; a stump splits at 20 and predicts the mean residual in each region: $-10$ and $+10$.
**Step 3.** With $\nu=0.1$ the predictions become $19$ and $21$ for the two regions.

**Answer.** $F_1=19$ below 20 and $21$ above it.

**Check.** A second stage fits the new residuals $-1$ and $+1$, so the model converges to the targets geometrically with ratio $1-\nu$ per stage.

### Common mistake

using deep trees with a large shrinkage; each stage then fits noise and the boosting collapses to a single overfitted model.
