# Bernstein's inequality

Bernstein's inequality belongs to probability_theory.concentration. This lesson separates the idea into three question families: variance term, bound and compare Hoeffding. Each section names the object, shows the computation and states how to check the result.

## Variance term

The first family asks for variance term. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Bound

The second family asks for bound. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Compare Hoeffding

The third family asks for compare Hoeffding. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood bernstein's inequality, not just memorised a formula.

## Theorem (Bernstein's inequality)

Let $X_1,\dots,X_n$ be independent with $E[X_i]=0$ and $|X_i|\le M$ almost surely, and let $v=\sum_{i=1}^nE[X_i^2]$. Then for every $t>0$
$$P\bigl(|S_n|\ge t\bigr)\le2\exp\!\left(-\frac{t^2}{2(v+Mt/3)}\right),\qquad S_n=\sum_{i=1}^nX_i.$$

## Proof

For $0<\lambda<3/M$, the bound $e^{u}\le1+u+u^2/(2(1-|u|/3))$ applied to $u=\lambda X_i$ and the zero-mean assumption give
$$E[e^{\lambda X_i}]\le\exp\!\left(\frac{\lambda^2E[X_i^2]}{2(1-M\lambda/3)}\right).$$
Multiplying over $i$ and applying Markov to $e^{\lambda S_n}$,
$$P(S_n\ge t)\le\exp\!\left(-\lambda t+\frac{\lambda^2v}{2(1-M\lambda/3)}\right).$$
Choosing $\lambda=t/(v+Mt/3)$ and simplifying the exponent gives $\exp(-t^2/(2(v+Mt/3)))$. The same bound applies to $-S_n$, and a union bound gives the factor two.

## Worked example

Let $X_i$ be independent with mean zero, variance $0.25$ and $|X_i|\le1$, and let $n=100$. Bound $P(|S_{100}|\ge10)$ by Bernstein and compare with Hoeffding.

**Step 1.** $v=100\cdot0.25=25$ and $M=1$, so $v+Mt/3=25+10/3=28.333$.

**Step 2.** The exponent is $-100/(2\cdot28.333)=-1.7647$, so Bernstein gives $2e^{-1.7647}=0.342$.

**Step 3.** Hoeffding with range $2$ gives $2e^{-2\cdot100/(100\cdot4)}=2e^{-0.5}=1.213$, which is vacuous.

**Answer.** Bernstein gives $P(|S_{100}|\ge10)\le0.342$, while Hoeffding gives the weaker bound $1.213$.

**Check.** The true probability is small, since $10$ is two standard deviations of $S_{100}$ with $\operatorname{sd}=\sqrt{25}=5$, so $P\approx0.046$; both bounds are valid and Bernstein is far tighter because it uses the variance rather than only the range.

### Common mistake

using $v$ as the sum of variances of the bounded variables without centring. Bernstein needs zero-mean summands; a nonzero mean shifts $S_n$ and the bound must be applied to $S_n-E[S_n]$.
