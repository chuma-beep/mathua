# McDiarmid's inequality

McDiarmid's inequality belongs to probability_theory.concentration. This lesson separates the idea into three question families: bounded difference, bound and function of independent variables. Each section names the object, shows the computation and states how to check the result.

## Bounded difference

The first family asks for bounded difference. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Bound

The second family asks for bound. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Function of independent variables

The third family asks for function of independent variables. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood mcdiarmid's inequality, not just memorised a formula.

## Theorem (Bounded differences)

Let \(X_1,\dots,X_n\) be independent and let \(f\) satisfy
\[
|f(x)-f(x')|\le c_i
\]
whenever \(x\) and \(x'\) differ only in coordinate \(i\). Then for every \(t>0\),
\[
\Pr(|f(X)-\mathbb{E}[f(X)]|\ge t)
\le 2\exp\left(-\frac{2t^2}{\sum_{i=1}^n c_i^2}\right).
\]

## Proof

Define the Doob martingale
\[
Z_i=\mathbb{E}[f(X)\mid X_1,\dots,X_i],
\qquad Z_0=\mathbb{E}[f(X)],
\qquad Z_n=f(X).
\]
The difference \(Z_i-Z_{i-1}\) is bounded: changing only coordinate \(i\) changes
\(f\) by at most \(c_i\), and conditional expectation preserves that range, so
\(|Z_i-Z_{i-1}|\le c_i\). Apply the Azuma-Hoeffding inequality to the martingale
difference sequence. Its increments are bounded by \(c_i\), so
\[
\Pr(|Z_n-Z_0|\ge t)
\le 2\exp\left(-\frac{2t^2}{\sum_i c_i^2}\right).
\]

## Worked example

Throw \(m=1000\) balls independently into \(n\) bins and let \(f\) be the number
of occupied bins. Moving one ball to a different bin changes at most two occupancy
indicators and therefore changes \(f\) by at most 1, so each \(c_i=1\) and
\(\sum_i c_i^2=1000\). With \(t=50\),
\[
2\exp\left(-\frac{2\cdot 50^2}{1000}\right) = 2e^{-5} = 2\cdot0.006738 = 0.013476.
\]

**Answer.** \(\Pr(|f-\mathbb{E}f|\ge50)\le0.0135\).

**Check.** \(2t^2=5000\), \(5000/1000=5\), and \(2e^{-5}=0.013476\).

### Common mistake

The constants \(c_i\) are worst-case coordinate sensitivities, not variances.
McDiarmid's inequality says nothing about the variance, and a small variance does
not make the \(c_i\) small. The bound is driven by how much one coordinate can move
the function, which is why it applies to the number of occupied bins without any
computation of that number's variance.
