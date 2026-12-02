# Hoeffding's inequality

Hoeffding's inequality belongs to probability_theory.concentration. This lesson separates the idea into three question families: range bound, sample-mean deviation and confidence. Each section names the object, shows the computation and states how to check the result.

## Range bound

The first family asks for range bound. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Sample-mean deviation

The second family asks for sample-mean deviation. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Confidence

The third family asks for confidence. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood hoeffding's inequality, not just memorised a formula.

## Theorem (Hoeffding inequality)

Let \(X_1,\dots,X_n\) be independent with \(a_i\le X_i\le b_i\), let
\(S=\sum_i X_i\), and let \(t>0\). Then
\[
\Pr(|S-\mathbb{E}[S]|\ge t)
\le 2\exp\left(-\frac{2t^2}{\sum_{i=1}^n (b_i-a_i)^2}\right).
\]

## Proof

Hoeffding's lemma states that a variable \(Y\) with \(a\le Y\le b\) and
\(\mathbb{E}[Y]=0\) satisfies
\[
\mathbb{E}[e^{sY}]\le \exp\left(\frac{s^2(b-a)^2}{8}\right)
\]
for every real \(s\). It follows from convexity of the exponential: on \([a,b]\),
\(e^{sy}\) lies below the chord joining its endpoint values, and taking expectations
makes the right side a function of \(s\) that is maximised at \(s=0\) after the
variance factor is extracted. Apply the lemma to \(Y_i=X_i-\mathbb{E}[X_i]\). Then
\[
\mathbb{E}\left[e^{s(S-\mathbb{E}S)}\right]
\le \exp\left(\frac{s^2}{8}\sum_i (b_i-a_i)^2\right).
\]
Markov's inequality gives
\[
\Pr(S-\mathbb{E}S\ge t)
\le \exp\left(\frac{s^2}{8}\sum_i(b_i-a_i)^2-st\right),
\]
and choosing \(s=4t/\sum_i(b_i-a_i)^2\) makes the exponent
\(-2t^2/\sum_i(b_i-a_i)^2\). The same argument with \(-S\) gives the other side, and
a union bound produces the factor 2.

## Worked example

Take 100 independent Bernoulli\((1/2)\) variables, so each lies in \([0,1]\) and
\(\sum_i(b_i-a_i)^2=100\). Bound the deviation of the sum from its mean by
\(t=10\). The exponent is
\[
-\frac{2\cdot 10^2}{100} = -2,
\]
so the bound is \(2e^{-2}=2\cdot0.135335=0.270671\).

**Answer.** \(\Pr(|S-50|\ge10)\le0.2707\).

**Check.** \(2t^2=200\), \(200/100=2\), and \(2e^{-2}=0.270671\). The exact two-sided
probability is about \(0.0569\), which is smaller, as an upper bound requires.

### Common mistake

Hoeffding's inequality needs a bounded range, not a known variance and not
normality. The variables may be discrete or skewed. What matters is that each
\(X_i\) stays inside a finite interval, because the bound is driven by the interval
lengths \(b_i-a_i\).
