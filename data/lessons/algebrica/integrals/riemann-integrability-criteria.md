# Riemann integrability criteria

The Riemann integral is built from two approximations: rectangles that sit above the graph and rectangles that sit below it. A bounded function is integrable exactly when those two approximations can be made arbitrarily close, and the criteria below decide when that happens without computing either one explicitly.

## Partitions, upper sums and lower sums

Let \(f : [a, b] \to \mathbb{R}\) be bounded. A **partition** of \([a, b]\) is a finite set
\[
P = \{a = x_0 < x_1 < \cdots < x_n = b\}.
\]
Write \(\Delta x_i = x_i - x_{i-1}\) and
\[
M_i = \sup_{[x_{i-1}, x_i]} f, \qquad m_i = \inf_{[x_{i-1}, x_i]} f.
\]
The **upper and lower Darboux sums** are
\[
U(f, P) = \sum_{i=1}^{n} M_i \Delta x_i, \qquad L(f, P) = \sum_{i=1}^{n} m_i \Delta x_i.
\]
Because \(m_i \le M_i\), every partition satisfies \(L(f, P) \le U(f, P)\). The **mesh** of \(P\) is \(\|P\| = \max_i \Delta x_i\).

Boundedness is part of the hypothesis. An unbounded function has \(M_i = \infty\) or \(m_i = -\infty\) on some interval, so neither sum is a real number; the Riemann integral is defined only for bounded functions.

**Lemma.** If \(Q\) refines \(P\), meaning \(P \subseteq Q\), then
\[
L(f, P) \le L(f, Q) \le U(f, Q) \le U(f, P).
\]

*Proof.* It is enough to add one point \(c \in (x_{i-1}, x_i)\), because a refinement is a finite sequence of such additions. On the split interval,
\[
\sup_{[x_{i-1}, c]} f \cdot (c - x_{i-1}) + \sup_{[c, x_i]} f \cdot (x_i - c) \le M_i (c - x_{i-1}) + M_i (x_i - c) = M_i \Delta x_i,
\]
and similarly
\[
\inf_{[x_{i-1}, c]} f \cdot (c - x_{i-1}) + \inf_{[c, x_i]} f \cdot (x_i - c) \ge m_i \Delta x_i.
\]
The other intervals are unchanged, so the upper sum cannot increase and the lower sum cannot decrease. Repeating the argument for each added point proves the lemma. \(\square\)

The **upper and lower integrals** are
\[
\overline{\int_a^b} f = \inf_P U(f, P), \qquad \underline{\int_a^b} f = \sup_P L(f, P),
\]
where the infimum and supremum run over all partitions. The lemma shows that refining only improves each side: upper sums move down and lower sums move up.

**Example.** For \(f(x) = x\) on \([0, 1]\) with the uniform partition \(P_n\) into \(n\) equal pieces, \(M_i = i/n\) and \(m_i = (i-1)/n\). Hence
\[
U(f, P_n) = \sum_{i=1}^{n} \frac{i}{n} \cdot \frac{1}{n} = \frac{n+1}{2n}, \qquad
L(f, P_n) = \sum_{i=1}^{n} \frac{i-1}{n} \cdot \frac{1}{n} = \frac{n-1}{2n},
\]
so
\[
U(f, P_n) - L(f, P_n) = \frac{1}{n}.
\]
The gap tends to \(0\) as \(n \to \infty\), and both sums tend to \(1/2\), which is the integral.

**Counterexample.** Let \(f\) be the Dirichlet function, equal to \(1\) on the rationals and \(0\) on the irrationals. Every interval of positive length contains both a rational and an irrational, so \(M_i = 1\) and \(m_i = 0\) for every \(i\), and
\[
U(f, P) - L(f, P) = \sum_i (1 - 0)\Delta x_i = b - a
\]
for every partition \(P\), however fine. Refining does not bring the two sums closer. The monotone improvement of each side is real, but it does not by itself force the gap to zero; the gap can stay at its maximum for every partition.

This is the reason the phrase "as the partition gets finer the two approximations are squeezed together" cannot be used as a definition or a proof. It is true for continuous functions and for monotone functions, and it is false for bounded functions in general.

## The epsilon criterion

A bounded function \(f\) on \([a, b]\) is **Riemann integrable** when the upper and lower integrals coincide:
\[
\overline{\int_a^b} f = \underline{\int_a^b} f.
\]
The common value is the integral \(\int_a^b f\).

**Theorem (epsilon criterion).** A bounded function \(f\) on \([a, b]\) is Riemann integrable if and only if, for every \(\varepsilon > 0\), there is a partition \(P\) with
\[
U(f, P) - L(f, P) < \varepsilon.
\]

*Proof.* Suppose first that \(f\) is integrable, with common value \(I\). By the definition of the upper and lower integrals, choose partitions \(P_1\) and \(P_2\) with
\[
U(f, P_1) < I + \frac{\varepsilon}{2}, \qquad L(f, P_2) > I - \frac{\varepsilon}{2}.
\]
Let \(P\) be a common refinement of \(P_1\) and \(P_2\), which exists by taking the union of the two sets of points. The refinement lemma gives
\[
U(f, P) \le U(f, P_1) < I + \frac{\varepsilon}{2}, \qquad L(f, P) \ge L(f, P_2) > I - \frac{\varepsilon}{2},
\]
so \(U(f, P) - L(f, P) < \varepsilon\).

Conversely, suppose that for every \(\varepsilon > 0\) there is a partition with the gap below \(\varepsilon\). For that partition,
\[
0 \le \overline{\int_a^b} f - \underline{\int_a^b} f \le U(f, P) - L(f, P) < \varepsilon.
\]
The left-hand difference is a fixed non-negative number, independent of \(\varepsilon\). A non-negative number smaller than every positive number is zero, so the upper and lower integrals coincide and \(f\) is integrable. \(\square\)

The oscillation of \(f\) on an interval is \(\omega_i = M_i - m_i\), and the gap is \(\sum_i \omega_i \Delta x_i\). The criterion therefore says that integrability is the possibility of making a weighted sum of oscillations small by choosing the partition, not the possibility of making the partition fine.

## Sufficient conditions and non-examples

**Theorem.** If \(f\) is continuous on \([a, b]\), then \(f\) is Riemann integrable.

*Proof.* A continuous function on a closed bounded interval is uniformly continuous. Given \(\varepsilon > 0\), choose \(\delta > 0\) such that \(|f(x) - f(y)| < \varepsilon/(b - a)\) whenever \(|x - y| < \delta\). Take any partition with mesh below \(\delta\). On each interval, \(M_i - m_i \le \varepsilon/(b-a)\), so
\[
U(f, P) - L(f, P) = \sum_i (M_i - m_i)\Delta x_i \le \frac{\varepsilon}{b-a}\sum_i \Delta x_i = \varepsilon.
\]
The epsilon criterion applies. \(\square\)

**Theorem.** If \(f\) is monotone on \([a, b]\), then \(f\) is Riemann integrable.

*Proof.* Suppose \(f\) is increasing. On \([x_{i-1}, x_i]\), the supremum is \(f(x_i)\) and the infimum is \(f(x_{i-1})\), so
\[
U(f, P) - L(f, P) = \sum_i \bigl(f(x_i) - f(x_{i-1})\bigr)\Delta x_i \le \|P\| \sum_i \bigl(f(x_i) - f(x_{i-1})\bigr) = \|P\|\bigl(f(b) - f(a)\bigr),
\]
because the sum telescopes. Given \(\varepsilon > 0\), choose a partition with mesh below \(\varepsilon/(f(b) - f(a))\) when \(f(b) > f(a)\); a constant function is trivially integrable. The epsilon criterion applies, and the decreasing case is the same with the signs reversed. \(\square\)

The bound is worth reading: the gap is at most the mesh times the total variation \(f(b) - f(a)\). For \(f(x) = x\) on \([0,1]\), the total variation is \(1\) and the gap is \(1/n\), which matches the computation above.

**Theorem.** If \(f\) is bounded and has finitely many discontinuities in \([a, b]\), then \(f\) is Riemann integrable.

*Sketch.* Let \(|f| \le M\). Given \(\varepsilon > 0\), cover the finitely many discontinuities by finitely many open intervals whose total length is below \(\varepsilon/(4M)\). On the complement, a finite union of closed intervals, \(f\) is uniformly continuous, so a sufficiently fine partition there has oscillation sum below \(\varepsilon/2\). Adding the boundary points of the cover produces a partition of \([a, b]\) whose total gap is below \(\varepsilon\). \(\square\)

**Example (Thomae's function).** Define \(f(x) = 1/q\) when \(x = p/q\) is rational in lowest terms with \(q \ge 1\), and \(f(x) = 0\) when \(x\) is irrational. This function is discontinuous at every rational and continuous at every irrational, so its discontinuity set is infinite, yet it is integrable with integral \(0\). For a given \(\varepsilon > 0\) there are only finitely many rationals with denominator \(q \le 1/\varepsilon\) in \([0,1]\); cover them by finitely many intervals of total length below \(\varepsilon\). On the rest of the interval, \(f < \varepsilon\), so the upper sum is at most \(\varepsilon + \varepsilon\). Hence the gap can be made small.

**Theorem (Lebesgue criterion).** A bounded function \(f\) on \([a, b]\) is Riemann integrable if and only if its set of discontinuities has Lebesgue measure zero.

The criterion explains both examples: the Dirichlet function is discontinuous everywhere, and \([a,b]\) does not have measure zero; Thomae's function is discontinuous on the countable set of rationals, which does have measure zero. The proof of the general criterion needs the language of measure theory, in particular the structure of open covers and the oscillation sets \(\{x : \omega_f(x) \ge 1/n\}\). The epsilon criterion proved above is the part that can be used without that language, and it is enough to prove integrability for continuous, monotone and finitely discontinuous functions.

The next concept, the fundamental theorem of calculus, shows that for a continuous integrand the integral can be differentiated back to the integrand. That theorem is a statement about the integral as a function of its upper limit; the criteria here decide when the integral exists at all.
