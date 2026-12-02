# Data poisoning

Data poisoning corrupts training data so that the learned model misbehaves. The attacker controls a fraction of the training set rather than the input at test time.

## The poisoning fraction

If an attacker controls \(k\) of \(n\) training points, the fraction is \(k/n\). Defences often bound that fraction explicitly.

## The influence

Influence functions estimate how one training point changes a prediction. A large influence marks a point worth auditing.

## The target

An attack can target availability by degrading overall accuracy. A targeted attack changes one chosen prediction instead.

To check your understanding, count the controlled points, estimate the influence and degrade accuracy.

Poisoning attacks the training set, so the model learns the wrong thing.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (poisoning attacks corrupt the training distribution)

An attacker who can insert $m$ training points can shift the learned parameters by at most an amount proportional to $m/n$ times the influence of each point; a backdoor attack instead inserts a trigger pattern correlated with a target label, so the model learns the trigger without degrading clean accuracy.

## Proof

The influence of a single training point on the parameters is $H^{-1}\nabla\ell_i$, so the total shift from $m$ inserted points is bounded by $m/n$ times the average influence when the empirical risk is convex. For a backdoor the trigger is a feature present only in the poisoned points, and the model learns it as a shortcut because it perfectly predicts the target label within the training distribution.

## Worked example

**Step 1.** $1\%$ of the training set poisoned with a trigger and label 0.
**Step 2.** Clean accuracy stays at $0.99$, and the attack success rate on triggered inputs reaches $0.95$.
**Step 3.** The trigger is a $3\times3$ patch occupying $0.1\%$ of the image.

**Answer.** clean accuracy $0.99$, attack success $0.95$.

**Check.** The backdoor is invisible in the clean accuracy because the trigger is absent from clean inputs, which is why accuracy monitoring does not catch it.

### Common mistake

assuming a model is safe because its validation accuracy is high; backdoors are designed to preserve exactly that number.
