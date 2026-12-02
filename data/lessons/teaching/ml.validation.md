# Train, Validation, and Test Splits

**Three splits:** Train to fit parameters, validate to tune hyperparameters and pick models, test to report one final unbiased number. Touching test during tuning leaks information and the final number lies.

## Worked: one 5-fold split

Take a dataset of 1000 points with $k = 5$:
1. Cut into 5 folds of 200 points each: fold 1 holds points 0–199, fold 2 holds 200–399, and so on.
2. Round 1 trains on folds 2–5 (800 points) and validates on fold 1 (200 points).
3. Rotate the held-out fold 5 times and average the 5 validation errors, that average estimates test error with lower variance than any single split.

So cross-validation buys reliability by averaging: every point validates exactly once, and no single lucky split decides.

## Worked: the cost of peeking

Take a 70/15/15 train/val/test split and a search over 50 hyperparameter settings:
1. Tuning honestly on validation picks the setting with validation error 0.20; test then reports about 0.21, close, unbiased.
2. Tuning directly on test picks the setting with test error 0.17, but that number was optimized, so fresh data sees about 0.22.
3. The 0.05 gap is pure leakage: the search overfit the test set itself.

So report on test exactly once, after all choices are frozen, reuse turns the unbiased estimate into another training metric.

## When a single split suffices

With very large data a single validation split is already stable: at a million points the split noise is negligible and 5-fold costs 5 full trainings for nothing. Cross-validate on small data; hold out once on big data.

## Theorem (validation estimates generalisation without touching the test set)

Splitting the data into train, validation and test sets at random gives an unbiased estimate of test performance only when the split respects the data's dependence structure; $k$-fold cross-validation averages $k$ such estimates and has variance about $1/k$ of a single split.

## Proof

Each held-out fold is independent of the model fitted without it, so its error is an unbiased estimate for a model trained on that fraction of the data. Averaging $k$ folds reduces the variance of the estimate because the folds partition the data and the estimates are negatively correlated. The dependence structure matters because neighbouring or same-subject examples leak information across the split.

## Worked example

**Step 1.** 1000 examples, 5-fold: each fold has 200 held out and 800 training.
**Step 2.** Fold accuracies $0.81,0.79,0.83,0.80,0.82$.
**Step 3.** Mean $0.81$, standard error $0.0075$.

**Answer.** cross-validated accuracy $0.810\pm0.008$.

**Check.** The spread across folds is $0.015$, consistent with the binomial standard error $\sqrt{0.81\cdot0.19/200}=0.028$ over two standard errors.

### Common mistake

shuffling time series before splitting; the model then sees the future and the validation score is meaningless.
