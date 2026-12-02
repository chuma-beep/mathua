# The Lindeberg condition

The Lindeberg condition belongs to probability_theory.limits. This lesson separates the idea into three question families: condition check, triangular array and CLT conclusion. Each section names the object, shows the computation and states how to check the result.

## Condition check

The first family asks for condition check. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Triangular array

The second family asks for triangular array. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## CLT conclusion

The third family asks for CLT conclusion. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the lindeberg condition, not just memorised a formula.

## Theorem (Lindeberg condition)

Let \(X_{n,1},\dots,X_{n,k_n}\) be independent with mean 0 and variances
\(\sigma_{n,k}^2\), and let \(s_n^2=\sum_k\sigma_{n,k}^2\). If for every
\(\varepsilon>0\),
\[
\frac{1}{s_n^2}\sum_{k=1}^{k_n}
\mathbb{E}\left[X_{n,k}^2\,\mathbf 1\{|X_{n,k}|>\varepsilon s_n\}\right]\to0,
\]
then \(S_n/s_n\to N(0,1)\) in distribution, where \(S_n=\sum_k X_{n,k}\).

## Proof

The characteristic function of \(S_n/s_n\) is
\(\prod_k\varphi_{n,k}(t/s_n)\). Taking logarithms and expanding each factor to
second order gives
\[
\log\prod_k\varphi_{n,k}(t/s_n)
=-\frac{t^2}{2}
+\sum_k\left(\log\varphi_{n,k}(t/s_n)+\frac{t^2\sigma_{n,k}^2}{2s_n^2}\right)
+o(1).
\]
The Lindeberg condition makes the bracket sum vanish uniformly on compact \(t\)
intervals: each remainder is controlled by
\(\mathbb{E}[\min(t^2X_{n,k}^2/s_n^2,\,|t|^3|X_{n,k}|^3/s_n^3)]\), and the
contribution of the region \(|X_{n,k}|>\varepsilon s_n\) is exactly what the
condition bounds. Hence the characteristic functions converge to \(e^{-t^2/2}\),
which is the standard normal law, and Levy's continuity theorem transfers the
convergence to distributions.

## Worked example

Take the triangular array \(X_{n,k}=\pm1/\sqrt n\) for \(k=1,\dots,n\), with
independent signs. Then \(\sigma_{n,k}^2=1/n\), \(s_n^2=1\), and \(|X_{n,k}|=1/\sqrt n\).
Given \(\varepsilon>0\), for all \(n>1/\varepsilon^2\) we have
\(|X_{n,k}|<\varepsilon=\varepsilon s_n\), so every indicator is zero and the
Lindeberg sum is exactly zero. The conclusion is that
\[
S_n=\frac{1}{\sqrt n}\sum_{k=1}^{n}\pm1
\]
converges in distribution to \(N(0,1)\), which is the classical central limit
theorem for bounded summands.

**Answer.** The Lindeberg ratio is 0 for \(n>1/\varepsilon^2\), so the condition holds and
\(S_n\Rightarrow N(0,1)\).

**Check.** For \(n=10000\) and \(\varepsilon=0.1\), \(1/\sqrt n=0.01<0.1\), so no summand
exceeds \(\varepsilon s_n=0.1\) and the sum of truncated second moments is zero.

### Common mistake

The Lindeberg condition is not the same as requiring bounded summands. It allows
unbounded variables provided that their contribution above any fixed multiple of
the total scale \(s_n\) becomes negligible. A single heavy-tailed term can satisfy
boundedness yet fail Lindeberg, and a bounded array can satisfy Lindeberg without
any uniform bound across \(n\).
