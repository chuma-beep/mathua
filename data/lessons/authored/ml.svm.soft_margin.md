# Soft-margin support vector machines

Soft-margin support vector machines studies a soft-margin SVM allows some margin violations in exchange for a wider margin. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Slack

Slack starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The margin

The margin carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The effect of C

The effect of C interprets the result and checks it against the definition. Compare with a second example and state what the answer means in soft-margin support vector machines.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (slack variables trade margin for violations)

The soft-margin problem minimises $\frac12\|w\|^2+C\sum_i\xi_i$ subject to $y_i(w^{\mathsf T}x_i+b)\ge1-\xi_i$ and $\xi_i\ge0$; small $C$ allows many violations and a wide margin, large $C$ enforces the hard margin.

## Proof

Each $\xi_i$ measures how far example $i$ falls inside the margin, so the objective is a trade between the margin width and the total violation. Eliminating the slacks turns the objective into $\frac12\|w\|^2+C\sum_i\max(0,1-y_if(x_i))$, which is the hinge loss with an L2 penalty. The constant $C$ is the inverse regularisation strength, so the two limits follow.

## Worked example

**Step 1.** A point with $y=1$ and $f(x)=0.5$ violates the margin by $0.5$.
**Step 2.** Its slack is $\xi=0.5$ and its cost is $0.5C$.
**Step 3.** With $C=1$ that contributes $0.5$; with $C=100$ it contributes $50$.

**Answer.** slack $0.5$, cost $0.5$ at $C=1$ and $50$ at $C=100$.

**Check.** The large $C$ makes the model prefer to classify the point correctly even at the cost of a much narrower margin, which is exactly the overfitting direction.

### Common mistake

choosing $C$ on the test set; the regularisation strength is a hyperparameter and must be selected by cross-validation.
