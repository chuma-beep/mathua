# Multiclass classification

## Reducing to binary problems

One-versus-rest trains one binary classifier per class, each separating that class from all the others. A problem with k classes therefore needs k classifiers.

One-versus-one trains a classifier for every pair of classes. The number of pairs is k times k minus one divided by two, and a vote combines their predictions.

## Direct multiclass models

A softmax model produces one score per class and converts the scores into probabilities that sum to one. Training minimises the cross-entropy between the predicted distribution and the true class.

For n examples and k classes the score matrix has n times k entries, and the predicted label is the column with the largest score in each row.

## Evaluation

Accuracy alone can hide poor performance on rare classes. A confusion matrix records counts for every true and predicted pair, and per-class precision and recall are read from its rows and columns.

Macro averaging treats every class equally, while micro averaging weights each class by its number of examples. The two agree only when the classes are balanced.

## Theorem (softmax cross entropy generalises the binary case)

For $K$ classes with logits $z$,
$$p_k=\frac{e^{z_k}}{\sum_je^{z_j}},\qquad \ell=-\log p_y,$$
and the gradient with respect to the logits is $p-e_y$, the same form as the binary case.

## Proof

Normalising the exponentials makes the outputs positive and sum to one, so they form a distribution. Differentiating the negative log of $p_y$: $\partial\ell/\partial z_k=-[\mathbb 1[k=y]-p_k]=p_k-\mathbb 1[k=y]$, using $\partial p_j/\partial z_k=p_j(\delta_{jk}-p_k)$. The softmax is shift-invariant in the logits, which is why one class can be fixed as the reference.

## Worked example

**Step 1.** Logits $(2,1,0)$.
**Step 2.** $e^z=(7.389,2.718,1)$, sum $11.107$, so $p=(0.665,0.245,0.090)$.
**Step 3.** For the true class 1 the loss is $-\log0.245=1.406$.

**Answer.** $p=(0.665,0.245,0.090)$, loss $1.406$.

**Check.** The gradient is $p-e_1=(0.665,-0.755,0.090)$, summing to zero as the shift invariance requires.

### Common mistake

applying a sigmoid to each logit independently; the outputs then do not sum to one and the loss is not the categorical likelihood.
