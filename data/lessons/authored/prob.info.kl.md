# Relative entropy and mutual information

Relative entropy and mutual information belongs to probability_theory.information. This lesson separates the idea into three question families: KL divergence, mutual information and chain rule. Each section names the object, shows the computation and states how to check the result.

## KL divergence

The first family asks for KL divergence. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Mutual information

The second family asks for mutual information. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Chain rule

The third family asks for chain rule. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood relative entropy and mutual information, not just memorised a formula.

## Theorem (Gibbs inequality)

For probability mass functions \(p\) and \(q\) on the same finite set, with
\(p(x)>0\) whenever \(q(x)>0\),
\[
D(p\Vert q)=\sum_x p(x)\log_2\frac{p(x)}{q(x)}\ge0,
\]
with equality if and only if \(p=q\). The divergence is not symmetric, so
\(D(p\Vert q)\ne D(q\Vert p)\) in general.

## Proof

Use \(\ln u\le u-1\), which is strict for \(u\ne1\):
\[
-D(p\Vert q)\ln 2
=\sum_x p(x)\ln\frac{q(x)}{p(x)}
\le\sum_x p(x)\left(\frac{q(x)}{p(x)}-1\right)
=\sum_x q(x)-\sum_x p(x)=1-1=0.
\]
Equality holds exactly when \(q(x)/p(x)=1\) for every \(x\) with \(p(x)>0\), that
is, when \(p=q\). Asymmetry follows from the definition: the sum is weighted by
\(p\), so exchanging the two laws changes the weights as well as the ratio.

## Worked example

Take \(p=(1/2,1/2)\) and \(q=(1/4,3/4)\). Then
\[
D(p\Vert q)
=\frac12\log_2\frac{1/2}{1/4}+\frac12\log_2\frac{1/2}{3/4}
=\frac12\log_2 2+\frac12\log_2\frac23.
\]
Now \(\log_2 2=1\) and \(\log_2(2/3)=1-\log_2 3=1-1.584963=-0.584963\), so
\[
D(p\Vert q)=0.5-0.292481=0.207519
\]
bits.

**Answer.** \(D(p\Vert q)=0.2075\) bits.

**Check.** \(0.5\cdot1=0.5\) and \(0.5\cdot(-0.584963)=-0.292481\); the sum is
\(0.207519\), which is positive as Gibbs requires.

### Common mistake

Relative entropy is not a distance. It is asymmetric and does not satisfy the
triangle inequality, so \(D(p\Vert q)=0.2075\) bits does not imply that
\(D(q\Vert p)\) has the same value. Here
\(D(q\Vert p)=0.25\log_2(1/2)+0.75\log_2(3/2)=0.0613\) bits, which is different.
