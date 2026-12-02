# Minimax decision rules

Minimax decision rules belongs to probability_theory.foundations. This lesson separates the idea into three question families: minimax value, least favorable prior and compare Bayes risk. Each section names the object, shows the computation and states how to check the result.

## Minimax value

The first family asks for minimax value. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Least favorable prior

The second family asks for least favorable prior. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Compare Bayes risk

The third family asks for compare Bayes risk. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood minimax decision rules, not just memorised a formula.

## Theorem (Minimax equals least favourable Bayes)

Let \(\Theta\) and \(A\) be finite, let \(L(\theta,a)\) be a bounded loss and let
\(R(\theta,\delta)=\mathbb{E}_{\theta}[L(\theta,\delta(X))]\) be the risk of a
randomised rule \(\delta\). Then
\[
\min_{\delta}\max_{\theta\in\Theta}R(\theta,\delta)
=
\max_{\pi}\min_{\delta}\sum_{\theta}\pi(\theta)R(\theta,\delta),
\]
where \(\pi\) ranges over priors on \(\Theta\). The common value is the minimax
risk, and a prior attaining the right side is least favourable.

## Proof

The left side is the upper value of a zero-sum game in which the statistician
chooses a randomised rule and nature chooses a parameter. Both action sets are
finite, so the mixed extension is a finite matrix game and von Neumann's minimax
theorem gives
\[
\min_{\delta}\max_{\pi}\sum_\theta \pi(\theta)R(\theta,\delta)
=
\max_{\pi}\min_{\delta}\sum_\theta \pi(\theta)R(\theta,\delta).
\]
For a fixed \(\delta\), the maximum over priors of the average risk is the maximum
over pure parameters \(\theta\), since a linear function on the simplex is maximised
at a vertex. So the left side equals \(\min_\delta\max_\theta R(\theta,\delta)\),
which is the minimax risk.

## Worked example

Take two states and two actions with loss matrix
\[
L=\begin{pmatrix}0&2\\1&0\end{pmatrix},
\]
where rows are states and columns are actions. A rule that plays action 1 with
probability \(q\) has risks \(R(\theta_1)=2(1-q)\) and \(R(\theta_2)=q\). Equalise
them: \(2-2q=q\), so \(q=2/3\) and the risk is \(2/3\) in both states. For the Bayes
side, a prior \(\pi\) on \(\theta_1\) gives action risks \(1-\pi\) and \(2\pi\);
equalising gives \(1-\pi=2\pi\), so \(\pi=1/3\) and the Bayes risk is \(2/3\).

**Answer.** The minimax risk is \(2/3\), attained by the mixture \(q=2/3\), and the least
favourable prior is \((1/3,2/3)\).

**Check.** At \(q=2/3\): \(R(\theta_1)=2(1/3)=2/3\) and \(R(\theta_2)=2/3\). At \(\pi=1/3\):
\(1-\pi=2/3\) and \(2\pi=2/3\). Both match.

### Common mistake

The minimax rule need not be a pure action. Here action 1 has worst-case risk
1 and action 2 has worst-case risk 2, while the mixture \(q=2/3\) lowers the
worst-case risk to \(2/3\). Randomisation is what equalises the risk across states,
and a search restricted to pure actions misses the minimax value.
