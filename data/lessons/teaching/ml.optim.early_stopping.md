# Early stopping

## Validation monitoring

Early stopping monitors a validation metric during training and ends the run when the metric has not improved for a fixed number of epochs. That number is the patience.

If the best validation epoch is b and the patience is p, training stops at epoch b plus p. The final model is usually the checkpoint from epoch b rather than the last epoch.

## Why it works

Training error usually keeps falling while validation error eventually rises, which is the signature of overfitting. Stopping near the minimum of the validation curve keeps the model before that turn.

Early stopping acts as a form of regularisation because it limits how far the parameters can move from their initial values. It is cheap because it needs no change to the training objective.

## Bookkeeping

If training is allowed to run to a fixed budget of T epochs, stopping at epoch b plus p saves T minus b minus p epochs compared with using the whole budget.

The best checkpoint is restored after stopping. Resuming from that point with a lower learning rate is a common alternative to a single stopping decision.

## Theorem (early stopping is a regulariser controlled by patience)

Monitoring validation loss and stopping after $p$ epochs without improvement limits the effective capacity of the model; for a quadratic objective with gradient descent, stopping at step $k$ from $w_0$ confines the solution to the Krylov space of dimension $k$, which is equivalent to a ridge penalty with a particular $\lambda(k)$.

## Proof

The equivalence comes from the fact that $k$ steps of gradient descent produce a polynomial in the Hessian of degree $k$ applied to the initial gradient, so the reachable set is a $k$-dimensional Krylov subspace. Ridge regression with the right $\lambda$ has its solution in the same family, and matching the two gives a monotone correspondence between $k$ and $\lambda$. Patience trades training time against the noise in the validation estimate.

## Worked example

**Step 1.** Validation loss falls for 12 epochs, then rises for 5.
**Step 2.** With patience 3 the run stops at epoch 15.
**Step 3.** The best checkpoint is epoch 12, whose validation loss is $0.31$ against $0.44$ at epoch 15.

**Answer.** stop at epoch 15 and restore epoch 12.

**Check.** Restoring the best checkpoint rather than the last one recovers $0.13$ of validation loss, which is larger than the gap between the two models' training losses.

### Common mistake

using the test set to decide when to stop; the test score is then optimistic and no longer estimates generalisation.
