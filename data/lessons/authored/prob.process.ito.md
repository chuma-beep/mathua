# Ito integrals

Ito integrals belongs to probability_theory.processes. This lesson separates the idea into three question families: integral mean, quadratic variation and Ito formula. Each section names the object, shows the computation and states how to check the result.

## Integral mean

The first family asks for integral mean. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Quadratic variation

The second family asks for quadratic variation. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Ito formula

The third family asks for Ito formula. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood ito integrals, not just memorised a formula.

## Theorem (mean and variance of the Ito integral)

Let \(H\) be a predictable process with \(E\int_0^tH_s^{2}\,ds<\infty\). The Ito integral
\[
I_t=\int_0^tH_s\,dB_s
\]
has \(E[I_t]=0\) and
\[
E\left[I_t^{2}\right]=E\int_0^tH_s^{2}\,ds.
\]
For deterministic \(H\) the variance is \(\int_0^tH_s^{2}\,ds\).

## Proof

For a simple predictable integrand \(H_s=\sum_{i}h_i\mathbf{1}_{(t_{i-1},t_i]}(s)\) with \(h_i\) bounded and \(\mathcal{F}_{t_{i-1}}\)-measurable, the integral is
\[
I_t=\sum_{i}h_i\left(B_{t_i}-B_{t_{i-1}}\right).
\]
Each increment is independent of \(h_i\) and has mean zero, so \(E[I_t]=0\). Distinct increments are independent and centred, hence
\[
E[I_t^{2}]=\sum_{i}E[h_i^{2}]\,(t_i-t_{i-1})=E\int_0^tH_s^{2}\,ds.
\]
A general predictable \(H\) is approximated in \(L^{2}(\Omega\times[0,t])\) by such simple integrands. The Ito isometry above shows that the map \(H\mapsto I_t\) is an isometry from that space into \(L^{2}(\Omega)\), so the identity passes to the limit, together with the mean-zero property.

## Worked example

Compute \(E[I_T]\) and \(E[I_T^{2}]\) for \(I_T=\int_0^{T}s\,dB_s\).

Here \(H_s=s\) is deterministic, so the mean is zero and
\[
E[I_T^{2}]=\int_0^{T}s^{2}\,ds=\frac{T^{3}}{3}.
\]
For \(T=1\) the variance is \(1/3\).

**Answer.** \(E[I_T]=0\) and \(E[I_T^{2}]=T^{3}/3\); at \(T=1\) the variance is \(1/3\).

**Check.** Integration by parts gives \(\int_0^{T}s\,dB_s=TB_T-\int_0^{T}B_s\,ds\). Its variance is
\[
T^{2}\cdot T-2T\int_0^{T}E[B_sB_T]\,ds+\operatorname{Var}\int_0^{T}B_s\,ds.
\]
The middle term is \(2T\int_0^{T}s\,ds=T^{3}\), and the last term is \(T^{3}/3\), so the total is \(T^{3}-T^{3}+T^{3}/3=T^{3}/3\), matching the isometry.

### Common mistake

The Ito integral is not a path-by-path Riemann-Stieltjes integral. Brownian paths have infinite variation, so the Riemann sums do not converge along every path, and the value depends on where the integrand is evaluated on each interval. The Ito integral fixes the left endpoint, which is what makes the mean zero. The Stratonovich integral uses the midpoint and has a different value.
