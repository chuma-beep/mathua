# Bayes risk

Bayes risk belongs to probability_theory.foundations. This lesson separates the idea into three question families: risk of estimator, Bayes estimator and compare. Each section names the object, shows the computation and states how to check the result.

## Risk of estimator

The first family asks for risk of estimator. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Bayes estimator

The second family asks for Bayes estimator. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Compare

The third family asks for compare. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood bayes risk, not just memorised a formula.

## Theorem (Bayes risk)

Let \(Y\in\{0,1\}\), let \(X\) have conditional probability
\(\eta(x)=\Pr(Y=1\mid X=x)\), and use the 0-1 loss. The Bayes classifier decides 1
when \(\eta(x)\ge1/2\), and its risk is
\[
R^{*}=\mathbb{E}\left[\min(\eta(X),1-\eta(X))\right]
=\frac12\left(1-\mathbb{E}|2\eta(X)-1|\right).
\]

## Proof

At a fixed \(x\), deciding 1 costs \(1-\eta(x)\) in expectation and deciding 0
costs \(\eta(x)\). The smaller of the two is \(\min(\eta,1-\eta)\), and choosing it
pointwise cannot increase the total risk, so the Bayes rule is the pointwise
minimiser. For the identity, note that
\[
\min(\eta,1-\eta)=\frac{1-|2\eta-1|}{2},
\]
because \(|2\eta-1|=1-2\min(\eta,1-\eta)\). Taking expectations gives the second
form.

## Worked example

Suppose \(\eta(X)=0.9\) with probability \(1/2\) and \(\eta(X)=0.2\) with
probability \(1/2\). Then
\[
R^{*} = \tfrac12\cdot0.1+\tfrac12\cdot0.2 = 0.15.
\]
For comparison, always deciding 0 has error \(\Pr(Y=1)=0.5\cdot0.9+0.5\cdot0.2=0.55\).

**Answer.** \(R^{*}=0.15\), against \(0.55\) for the constant rule.

**Check.** \(\mathbb{E}|2\eta-1|=0.5\cdot0.8+0.5\cdot0.6=0.7\), so
\(R^{*}=0.5(1-0.7)=0.15\).

### Common mistake

Bayes risk is not the training error of a fitted classifier. It is the
population error of the best possible rule, averaged over \(X\) and \(Y\). A model
can fit its training sample perfectly and still have a positive Bayes risk, and no
classifier can drive the population error below \(R^{*}\).
