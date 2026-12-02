# The local central limit theorem

The local central limit theorem belongs to probability_theory.limits. This lesson separates the idea into three question families: lattice correction, point probability and approximation. Each section names the object, shows the computation and states how to check the result.

## Lattice correction

The first family asks for lattice correction. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Point probability

The second family asks for point probability. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Approximation

The third family asks for approximation. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the local central limit theorem, not just memorised a formula.

## Theorem (Local central limit theorem)

Let \(X_1,X_2,\dots\) be independent integer-valued variables with mean \(\mu\),
variance \(\sigma^2\), and a common lattice span 1. Then for \(S_n=\sum_{i=1}^n X_i\),
\[
\Pr(S_n=k)
=\frac{1}{\sigma\sqrt n}\,\varphi\!\left(\frac{k-n\mu}{\sigma\sqrt n}\right)+o\!\left(\frac{1}{\sqrt n}\right)
\]
uniformly in \(k\), where \(\varphi\) is the standard normal density. In particular
\(\Pr(S_n=k)\approx \frac{1}{\sigma\sqrt{2\pi n}} \exp\left(-\frac{(k-n\mu)^2}{2n\sigma^2}\right).\)

## Proof

Let \(p_n(k)=\Pr(S_n=k)\) and let \(\psi(t)=\mathbb{E}[e^{itX_1}]\) be the
characteristic function. Fourier inversion on the integer lattice gives
\[
p_n(k)=\frac{1}{2\pi}\int_{-\pi}^{\pi}\psi(t)^n e^{-ikt}\,dt.
\]
Near \(t=0\), \(\log\psi(t)=i\mu t-\sigma^2t^2/2+O(t^3)\), so
\(\psi(t)^n\approx e^{in\mu t-n\sigma^2t^2/2}\). Substituting
\(t=u/(\sigma\sqrt n)\) and extending the integration range produces
\[
p_n(k)\approx\frac{1}{2\pi\sigma\sqrt n}
\int_{-\infty}^{\infty}e^{-u^2/2}e^{-i(k-n\mu)u/(\sigma\sqrt n)}\,du,
\]
which is the inverse Fourier transform of a normal density evaluated at
\((k-n\mu)/(\sigma\sqrt n)\). The \(o(1/\sqrt n)\) term comes from bounding
\(|\psi(t)|<1\) away from \(t=0\), where the contributions decay exponentially in
\(n\).

## Worked example

Take \(n=100\) fair coin flips, so \(S_{100}\) is Binomial\((100,1/2)\) with
\(\mu=1/2\) and \(\sigma^2=1/4\). The local approximation at \(k=50\) is
\[
\Pr(S_{100}=50)\approx\frac{1}{\sigma\sqrt{2\pi n}}
=\frac{1}{0.5\sqrt{2\pi\cdot100}}
=\frac{1}{5\sqrt{2\pi}}.
\]
Now \(\sqrt{2\pi}=2.506628\), so the value is \(1/12.53314=0.079789\).

**Answer.** \(\Pr(S_{100}=50)\approx0.07979\). The exact value is
\(\binom{100}{50}/2^{100}=0.079589\), so the error is about \(0.0002\).

**Check.** \(\sigma\sqrt n=0.5\cdot10=5\), and \(1/(5\cdot2.506628)=1/12.53314=0.079789\).

### Common mistake

The local theorem estimates a point probability, so it carries the factor
\(1/(\sigma\sqrt n)\). The ordinary central limit theorem estimates a distribution
function and has no such factor; applying the density value directly as if it were a
probability is the usual error.
