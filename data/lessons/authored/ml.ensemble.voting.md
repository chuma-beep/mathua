# Voting classifiers

## Votes

A voting classifier combines the labels predicted by several models. In hard voting each model contributes one vote. The label with the most votes wins.

The vote count is not the same as a probability. A model that predicts a label contributes one vote regardless of its confidence.

## Majority

A majority requires more than half of the votes. With five voters, three votes are a majority. With an even number of voters, a tie is possible.

The winning margin is the difference between the winning and losing vote counts. A larger margin means the ensemble is less divided.

## Ties

A tie has no strict majority. The tie rule decides the output, for example by choosing the smallest label or by using a fallback model. The rule must be fixed before evaluation.

Report the tie rule with the result. A tie broken arbitrarily makes the ensemble difficult to reproduce.

A final check is to restate the answer in the units and context of the original question. If the result is plausible and the units match, the calculation is ready.

## Theorem (voting combines independent classifiers)

Hard voting takes the majority label; soft voting averages predicted probabilities. For $m$ classifiers each with accuracy $p>1/2$ and independent errors, the majority is correct with probability $\sum_{k>\frac m2}\binom mkp^k(1-p)^{m-k}$, which rises rapidly with $m$.

## Proof

Each classifier is a Bernoulli trial with success probability $p$, so the number of correct votes is binomial and the majority is correct exactly when more than half the votes are. The sum is the binomial tail, which tends to 1 as $m$ grows for $p>1/2$ by the law of large numbers. Independence is the crucial hypothesis: with correlated errors the effective number of trials is smaller.

## Worked example

**Step 1.** Three classifiers with accuracies $0.7$, independent.
**Step 2.** Majority correct: $\binom32(0.7)^2(0.3)+\binom33(0.7)^3=0.441+0.343=0.784$.
**Step 3.** With five classifiers the probability is $0.837$.

**Answer.** $0.784$ for three and $0.837$ for five, against $0.7$ for one.

**Check.** The gain comes entirely from the independence assumption; if the classifiers share training data their errors correlate and the improvement shrinks.

### Common mistake

averaging probabilities from models trained on the same features with the same algorithm; their errors are highly correlated and the ensemble adds little.
