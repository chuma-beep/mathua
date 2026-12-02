# Log loss and proper scoring rules

Log loss scores a predicted probability for a binary label. It is a proper scoring rule, so honest probabilities are rewarded over confident guesses.

## Log loss for one example

For a positive label and predicted probability p, log loss is minus the logarithm of p. In base 2 the answer is an exact number of bits. A smaller predicted probability for the true label gives a larger loss.

## Proper scoring rules

A scoring rule is proper when the expected score is optimized by the true probability. Log loss has that property. Accuracy alone does not reward calibrated probabilities.

## Log loss and accuracy

Accuracy counts correct labels and ignores confidence. Log loss penalizes confident mistakes heavily. Two models with equal accuracy can have very different log loss.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

A complete answer states the governing relation, substitutes the given values and reports the result with the correct sign and units.

## Theorem (log loss is a proper scoring rule)

$\mathrm{LogLoss}=-\frac1N\sum_i\bigl[y_i\log p_i+(1-y_i)\log(1-p_i)\bigr]$ is strictly proper: its expectation is minimised uniquely by the true conditional probability, and it penalises confident mistakes without bound.

## Proof

Write the expectation for a single example with true probability $q$: $-q\log p-(1-q)\log(1-p)$, which is the cross entropy between $q$ and $p$. Its derivative is $-q/p+(1-q)/(1-p)$, vanishing at $p=q$, and the second derivative $q/p^2+(1-q)/(1-p)^2$ is positive, so the minimum is unique. A confident wrong prediction makes the logarithm diverge, which is the unbounded penalty.

## Worked example

**Step 1.** Predictions $0.9,0.8,0.3$ for labels $1,1,0$.
**Step 2.** Terms $0.105,0.223,0.357$.
**Step 3.** Mean $=0.228$.

**Answer.** log loss $0.228$.

**Check.** A prediction of $0.99$ for a label of $0$ contributes $4.605$, more than ten times any term here, which shows the penalty for overconfidence.

### Common mistake

comparing log loss across datasets with different class balances; the baseline changes with the prevalence.
