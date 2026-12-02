# Entropy of a random variable

Entropy of a random variable belongs to probability_theory.information. This lesson separates the idea into three question families: entropy, joint entropy and maximum entropy. Each section names the object, shows the computation and states how to check the result.

## Entropy

The first family asks for entropy. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Joint entropy

The second family asks for joint entropy. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Maximum entropy

The third family asks for maximum entropy. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood entropy of a random variable, not just memorised a formula.

## Theorem (Maximum entropy)

For a random variable \(X\) on a finite set \(\mathcal X\) with probabilities
\(p(x)>0\),
\[
H(X)=-\sum_{x}p(x)\log_2 p(x)
\]
satisfies \(H(X)\le\log_2|\mathcal X|\), with equality if and only if \(p\) is
uniform. Moreover \(H(X,Y)\le H(X)+H(Y)\), with equality if and only if \(X\) and
\(Y\) are independent.

## Proof

Let \(n=|\mathcal X|\). Then
\[
\log_2 n-H(X)=\sum_x p(x)\log_2\frac{1}{n p(x)}.
\]
Since \(\ln u\le u-1\) for \(u>0\),
\[
\sum_x p(x)\ln\frac{1}{n p(x)}
\le \sum_x p(x)\left(\frac{1}{n p(x)}-1\right)
=1-1=0,
\]
so \(\log_2 n-H(X)\le0\), with equality only when \(np(x)=1\) for every \(x\).
For the joint bound, apply the same inequality to the joint law and the product of
the marginals:
\[
H(X)+H(Y)-H(X,Y)
=\sum_{x,y}p(x,y)\log_2\frac{p(x,y)}{p(x)p(y)}
\ge0,
\]
again by \(\ln u\le u-1\), with equality only when \(p(x,y)=p(x)p(y)\).

## Worked example

Let \(X\) take four values with probabilities \(1/2\), \(1/4\), \(1/8\), \(1/8\).
Then
\[
H(X)=\frac12\log_2 2+\frac14\log_2 4+\frac18\log_2 8+\frac18\log_2 8
=\frac12+\frac12+\frac38+\frac38 = 1.75
\]
bits. The uniform distribution on four values has entropy \(\log_2 4=2\), and
\(1.75<2\), as the bound requires.

**Answer.** \(H(X)=1.75\) bits, below the maximum of 2 bits.

**Check.** \(0.5\cdot1=0.5\), \(0.25\cdot2=0.5\), and two terms \(0.125\cdot3=0.375\);
the sum is \(0.5+0.5+0.375+0.375=1.75\).

### Common mistake

Entropy is not the number of values the variable can take. A variable on four
values can have entropy anywhere from 0 (certain) to 2 bits (uniform). Counting
outcomes ignores the probabilities, and a distribution concentrated on one value
has almost no entropy despite having a large support.
