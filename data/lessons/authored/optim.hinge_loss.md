# The hinge loss

The hinge loss penalises a margin that is too small and is zero once the margin is wide enough. It is the loss behind the support vector machine.

## The margin

The margin is the signed distance of a point from the decision boundary. A correct classification with a comfortable margin has a large positive margin.

## The loss value

The loss is the positive part of one minus the margin. A margin of at least one costs nothing and a margin below one costs the shortfall.

## The subgradient

The slope is negative one while the margin is below one and zero above it. At the kink the subdifferential is the interval between them.

To check your understanding, take the signed distance, subtract the margin from one and compare the margin with one.

The zero region is what makes the solution sparse in the support vectors. Points already classified well stop pulling on the boundary.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

A binary classifier with label \(y = +1\) scores \(s = 0.3\) on an example. The hinge loss is \(\max(0, 1 - y s)\).

**Step 1.** The margin is \(y s = 0.3\).

**Step 2.** The loss is \(1 - 0.3 = 0.7\), since the margin is below \(1\).

**Step 3.** A second example has \(y = +1\) and \(s = 1.4\): the margin exceeds one, so the loss is \(0\).

**Step 4.** For the first example the subgradient with respect to \(s\) is \(-y = -1\), so a gradient step on \(w\) moves in the direction \(y x\). For the second example the subgradient is \(0\).

**Answer.** Loss \(0.7\) on the first example, \(0\) on the second.

**Check.** At margin exactly \(1\) the loss is \(0\) and the subdifferential is the interval \([-y, 0]\), so the point is on the boundary between the two regimes.

## Derivation

The hinge is the pointwise maximum of two affine functions, \(0\) and \(1 - ys\), so it is convex and its subdifferential is the convex hull of the active pieces' gradients. Minimising the regularised empirical risk
\[
\frac{1}{n}\sum_i \max(0, 1 - y_i w^\top x_i) + \lambda \|w\|^2
\]
produces a maximum-margin classifier: only points with margin below one contribute a gradient, and the optimum depends on those support vectors alone. The loss is an upper bound on the \(0\)-\(1\) misclassification loss, because a wrong sign always has margin at most zero and costs at least one, while a correct prediction with margin above one costs nothing.

### Common mistake

Reading a zero hinge loss as "correctly classified with confidence". Zero only means the margin exceeds one; the model's score is still uncalibrated and says nothing about a probability.
