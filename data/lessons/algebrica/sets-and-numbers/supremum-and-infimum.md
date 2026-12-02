# Supremum and Infimum

A set of real numbers can fail to have a largest element and still have a sharp upper edge: \((0,1)\) has no maximum, yet nothing above \(1\) is needed to bound it. The supremum is that edge. Its existence is the one order property that separates \(\mathbb{R}\) from \(\mathbb{Q}\).

## The completeness axiom

Let \(A \subseteq \mathbb{R}\) be non-empty. A number \(M\) is an **upper bound** of \(A\) when \(a \le M\) for every \(a \in A\); then \(A\) is **bounded above**. A number \(m\) is a **lower bound** when \(a \ge m\) for every \(a \in A\); then \(A\) is **bounded below**. Upper bounds are never unique: if \(M\) bounds \(A\), so does every larger number.

**Completeness axiom.** Every non-empty subset of \(\mathbb{R}\) that is bounded above has a least upper bound in \(\mathbb{R}\).

This is not a theorem about algebra. It is the axiom that rules out gaps in the line, and \(\mathbb{Q}\) satisfies every ordered-field axiom while failing it. Consider

\[
A = \{\, q \in \mathbb{Q} : q > 0 \text{ and } q^2 < 2 \,\}.
\]

The set is non-empty (\(1 \in A\)) and bounded above in \(\mathbb{Q}\) by \(2\). It has no least upper bound in \(\mathbb{Q}\). Suppose \(s \in \mathbb{Q}\) were one. Since no rational squares to \(2\), either \(s^2 < 2\) or \(s^2 > 2\). If \(s^2 < 2\), choose a small rational \(\delta > 0\) with \((s+\delta)^2 < 2\); then \(s+\delta \in A\), so \(s\) is not an upper bound. If \(s^2 > 2\), choose \(\delta > 0\) with \((s-\delta)^2 > 2\); then \(s-\delta\) is still an upper bound, so \(s\) is not the least one. Both cases contradict the choice of \(s\).

Inside \(\mathbb{R}\) the same set has the least upper bound \(\sqrt{2}\), because completeness supplies one and \(s^2 = 2\) is the only value that survives the argument above. The distinction matters: in \(\mathbb{Q}\) the supremum **does not exist**; it is not a real number sitting outside the space.

## Upper and lower bounds

For a non-empty \(A \subseteq \mathbb{R}\), the **supremum** \(\sup A\) is the least upper bound, and the **infimum** \(\inf A\) is the greatest lower bound. When \(A\) is unbounded above, write \(\sup A = +\infty\); when unbounded below, \(\inf A = -\infty\).

The useful form of the definition is local. A number \(s\) is \(\sup A\) exactly when

\[
\text{(i) } a \le s \text{ for all } a \in A, \qquad
\text{(ii) for every } \varepsilon > 0 \text{ there is } a \in A \text{ with } a > s - \varepsilon .
\]

Condition (i) says \(s\) bounds \(A\); condition (ii) says no smaller number does. The pair determines \(s\) uniquely: if \(s\) and \(s'\) both satisfy it, then \(s \le s'\) and \(s' \le s\), so \(s = s'\). Dually, \(i = \inf A\) exactly when \(i \le a\) for all \(a \in A\) and every \(\varepsilon > 0\) admits \(a \in A\) with \(a < i + \varepsilon\).

**Example.** Two examples show the edge need not belong to the set. For \(A = (0,1)\), the number \(1\) satisfies both conditions: it bounds the interval, and for any \(\varepsilon > 0\) the point \(\max(1/2, 1-\varepsilon/2)\) lies in \(A\) and exceeds \(1-\varepsilon\). Hence \(\sup(0,1) = 1\), while \(1 \notin (0,1)\). For \(A = \{\, 1 - 1/n : n \ge 1 \,\}\), again \(\sup A = 1\): every element is below \(1\), and \(1 - 1/n > 1 - \varepsilon\) once \(n > 1/\varepsilon\). The infimum is \(0\), also not in the set.

## Supremum

The least-upper-bound definition and the \(\varepsilon\)-condition are equivalent, and the proof is the definition read twice.

**Proposition.** Let \(A \neq \emptyset\) and let \(s\) be an upper bound of \(A\). Then \(s = \sup A\) if and only if for every \(\varepsilon > 0\) there is \(a \in A\) with \(a > s - \varepsilon\).

*Proof.* If \(s = \sup A\) and some \(\varepsilon > 0\) had \(a \le s - \varepsilon\) for all \(a \in A\), then \(s - \varepsilon\) would be a smaller upper bound, contradicting minimality. Conversely, suppose the \(\varepsilon\)-condition holds and \(M\) is any upper bound of \(A\). If \(M < s\), take \(\varepsilon = s - M > 0\); the condition gives \(a \in A\) with \(a > s - \varepsilon = M\), contradicting that \(M\) bounds \(A\). So \(s \le M\) for every upper bound, and \(s\) is the least one. \(\square\)

The same idea gives a sequential characterisation, which is how suprema are computed in practice.

**Proposition.** \(s = \sup A\) if and only if \(s\) is an upper bound of \(A\) and there is a sequence \((a_n)\) in \(A\) with \(a_n \to s\).

*Proof.* If \(s = \sup A\), apply the \(\varepsilon\)-condition with \(\varepsilon = 1/n\): choose \(a_n \in A\) with \(s - 1/n < a_n \le s\). Then \(0 \le s - a_n < 1/n\), so \(a_n \to s\). Conversely, suppose \(a_n \in A\) and \(a_n \to s\). If \(M < s\) were an upper bound, choose \(N\) with \(|a_n - s| < s - M\) for \(n \ge N\); then \(a_n > M\), contradicting that \(M\) bounds \(A\). Hence no number below \(s\) bounds \(A\), and \(s = \sup A\). \(\square\)

A function can be read the same way. Let \(f(x) = x/(1+x)\) on \((0,\infty)\). It is increasing, because \(f'(x) = 1/(1+x)^2 > 0\), and \(f(x) < 1\) for every \(x > 0\), while \(f(x) \to 1\) as \(x \to \infty\). So the range \(f((0,\infty)) = (0,1)\) has supremum \(1\), not attained, and infimum \(0\), also not attained. The sequence \(x_n = n\) gives \(f(x_n) \to 1\), which is the sequential characterisation applied to the range.

Infima are the mirror image: reverse every inequality and replace "least upper" by "greatest lower". Thus \(\inf\{\, 1/n : n \ge 1 \,\} = 0\), and the dual \(\varepsilon\)-condition reads: for every \(\varepsilon > 0\) there is \(a \in A\) with \(a < i + \varepsilon\).

### Counterexample

In $\mathbb{Q}$ the completeness axiom fails, and the failure is exactly the missing supremum. Let $S = \{q \in \mathbb{Q} : q \ge 0,\ q^2 < 2\}$. It is nonempty and has rational upper bounds, for instance $2$, since $2^2 = 4 > 2$. If a least rational upper bound $s$ existed, then $s^2 = 2$ by the usual argument: $s^2 < 2$ would make $s + \varepsilon$ still in $S$ for small rational $\varepsilon$, and $s^2 > 2$ would make some smaller rational an upper bound. No rational squares to $2$, so the least upper bound does not exist in $\mathbb{Q}$, although it does in $\mathbb{R}$, where it is $\sqrt2$. The same set shows that a bounded set need not have a rational supremum and that completeness is a property of the field, not of the set.
