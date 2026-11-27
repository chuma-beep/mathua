# Functions of Bounded Variation

A function of bounded variation is a function whose graph has finite total up-and-down travel. The definition does not ask for continuity or differentiability. It asks that the sums of absolute changes over finer and finer partitions stay bounded. That single condition is strong enough to give a Jordan decomposition into two increasing functions and a complete normed space, and weak enough to include step functions.

## Partitions and variation

**Definition.** Let \(f : [a,b] \to \mathbb{R}\) be a real-valued function, finite at every point. A **partition** of \([a,b]\) is a finite set

\[
P = \{a = x_0 < x_1 < \dots < x_n = b\}.
\]

The variation sum of \(f\) over \(P\) is

\[
S_P(f) = \sum_{i=1}^{n} \bigl| f(x_i) - f(x_{i-1}) \bigr|.
\]

The **total variation** of \(f\) on \([a,b]\) is the supremum over all partitions,

\[
V_a^b(f) = \sup_{P} S_P(f) \in [0,\infty].
\]

The function \(f\) has **bounded variation** on \([a,b]\), written \(f \in BV[a,b]\), when \(V_a^b(f) < \infty\). The notation \(V(f)\) is used when the interval is clear.

The definition has three parts that are easy to lose. The partitions are finite and include both endpoints. The function is real-valued and finite on the closed interval, so an expression such as \(1/x\) on \((0,1]\) is outside the definition until it is extended or the interval is changed. The supremum is taken over all partitions, not only over uniform ones. Without those clauses the object is ambiguous.

**Proposition.** If \(f \in BV[a,b]\), then \(f\) is bounded and

\[
|f(x)| \le |f(a)| + V_a^b(f) \qquad \text{for every } x \in [a,b].
\]

*Proof.* For \(x \in [a,b]\), the two-point partition \(a < x\) together with the endpoint \(b\) gives

\[
|f(x) - f(a)| \le S_{\{a,x,b\}}(f) \le V_a^b(f).
\]

The triangle inequality then gives \(|f(x)| \le |f(a)| + |f(x)-f(a)| \le |f(a)| + V_a^b(f)\). \(\square\)

**Example.** The function \(f(x) = x^2\) is increasing on \([0,1]\), so every variation sum telescopes:

\[
S_P(f) = \sum_i (x_i^2 - x_{i-1}^2) = 1 - 0 = 1.
\]

Hence \(V_0^1(x^2) = 1\). More generally, a monotone function satisfies

\[
V_a^b(f) = |f(b) - f(a)|,
\]

because the absolute values can be dropped for an increasing function and the sum telescopes. For a decreasing function the same computation gives \(f(a)-f(b)\).

**Example.** Let \(f(x) = \sin x\) on \([0,2\pi]\). It increases from \(0\) to \(1\) on \([0,\pi/2]\), decreases from \(1\) to \(-1\) on \([\pi/2,3\pi/2]\), and increases from \(-1\) to \(0\) on \([3\pi/2,2\pi]\). The total variation is

\[
1 + 2 + 1 = 4.
\]

The variation is not the range of the function, which is \([-1,1]\) and has length \(2\). It counts the travel, including the return trip.

**Example.** A step function with jumps of sizes \(2\), \(3\) and \(1\) at three interior points has total variation \(2+3+1=6\) if all jumps go upward. If the middle jump is downward, the absolute value makes its contribution \(3\) again, so the total variation is the sum of the absolute jump sizes.

**Counterexample (continuous does not imply bounded variation).** Define

\[
f(x) =
\begin{cases}
0, & x = 0, \\[2pt]
x \sin(1/x), & 0 < x \le 1.
\end{cases}
\]

The function is continuous at \(0\) because \(|x\sin(1/x)| \le |x| \to 0\). It is not of bounded variation. At the points

\[
x_k = \frac{1}{\pi/2 + k\pi}, \qquad k = 0, 1, 2, \dots,
\]

we have \(\sin(1/x_k) = (-1)^k\), so \(f(x_k) = (-1)^k x_k\). Consecutive values have opposite signs, hence

\[
|f(x_k) - f(x_{k+1})| = x_k + x_{k+1}.
\]

Using the partition \(0 < x_N < x_{N-1} < \dots < x_0 < 1\), the variation sum is at least

\[
\sum_{k=0}^{N-1} (x_k + x_{k+1})
\ge \frac{2}{\pi} \sum_{k=0}^{N-1} \frac{1}{k+1},
\]

which diverges as \(N \to \infty\). The variation is unbounded. Continuity controls the size of the oscillations near \(0\), not their number.

## The Jordan decomposition

The main structural theorem says that bounded variation is exactly the difference of two increasing functions. The construction is explicit and uses the positive and negative parts of the variation.

For \(a \le x \le b\), define

\[
P_a^x(f) = \sup_{P} \sum_{i=1}^{n} \max\bigl(f(x_i) - f(x_{i-1}), 0\bigr),
\]

\[
N_a^x(f) = \sup_{P} \sum_{i=1}^{n} \max\bigl(f(x_{i-1}) - f(x_i), 0\bigr),
\]

where the supremum is over finite partitions of \([a,x]\). These are the **positive variation** and the **negative variation**. Both are nondecreasing functions of \(x\), because a partition of \([a,x]\) extends to a partition of \([a,y]\) for \(y > x\) by adding the point \(y\), and the added term is nonnegative.

**Lemma.** For every \(x \in [a,b]\),

\[
P_a^x(f) + N_a^x(f) = V_a^x(f), \qquad P_a^x(f) - N_a^x(f) = f(x) - f(a).
\]

*Proof.* For a fixed partition \(P\), let \(A_P\) and \(B_P\) be the two sums. Since \(|t| = \max(t,0) + \max(-t,0)\),

\[
A_P + B_P = S_P(f).
\]

Taking suprema over a common refinement of a partition for \(A\) and one for \(B\) gives \(P + N = V\). More explicitly, every partition satisfies \(A_P + B_P = S_P(f) \le V\), so \(P + N \le V\). Conversely, any two partitions have a common refinement \(R\), and \(A_R + B_R \ge A_P + B_Q\), so \(V \le P + N\). For the difference, \(A_P - B_P = f(x) - f(a)\) for every partition, because the positive and negative parts telescope separately. Hence \(A_P = f(x) - f(a) + B_P \le f(x) - f(a) + N\), so \(P - N \le f(x) - f(a)\). The same argument with the roles exchanged gives \(N - P \le -(f(x)-f(a))\), so \(P - N \ge f(x) - f(a)\). The two inequalities give equality. \(\square\)

The Jordan decomposition is a derivation from the two variation functions, not a restatement of the definition.

**Theorem (Jordan decomposition).** A function \(f\) has bounded variation on \([a,b]\) if and only if there are nondecreasing functions \(g, h : [a,b] \to \mathbb{R}\) with

\[
f(x) = g(x) - h(x) \qquad \text{for every } x \in [a,b].
\]

*Proof.* Suppose first that \(f \in BV[a,b]\). Define

\[
g(x) = f(a) + P_a^x(f), \qquad h(x) = N_a^x(f).
\]

The lemma gives

\[
g(x) - h(x) = f(a) + P_a^x(f) - N_a^x(f) = f(a) + f(x) - f(a) = f(x).
\]

Both \(P_a^x(f)\) and \(N_a^x(f)\) are nondecreasing in \(x\), so \(g\) and \(h\) are nondecreasing.

Conversely, suppose \(f = g - h\) with \(g\) and \(h\) nondecreasing. For any partition,

\[
\sum_i |f(x_i) - f(x_{i-1})|
\le \sum_i |g(x_i) - g(x_{i-1})| + \sum_i |h(x_i) - h(x_{i-1})|.
\]

For an increasing function the absolute values can be dropped and the sums telescope, so

\[
V_a^b(f) \le \bigl(g(b)-g(a)\bigr) + \bigl(h(b)-h(a)\bigr) < \infty.
\]

Thus \(f\) has bounded variation. \(\square\)

The decomposition is not unique: adding the same increasing function to both \(g\) and \(h\) leaves \(f\) unchanged. The construction above is the canonical one with \(h(a)=0\).

**Corollary.** A function of bounded variation has at most countably many discontinuities. At every discontinuity the left and right limits exist.

*Proof sketch.* The functions \(g\) and \(h\) are monotone. A monotone function has at most countably many discontinuities: for each positive integer \(m\), only finitely many jumps can exceed \(1/m\), because the total increase is finite. The union over \(m\) of those finite sets is countable. A monotone function has a left limit and a right limit at every point of the interval. The difference \(f = g - h\) therefore has one-sided limits at every point, and it can fail to be continuous only where \(g\) or \(h\) fails, a countable set. \(\square\)

A discontinuity of a bounded variation function is either a jump, where the two one-sided limits differ, or a removable discontinuity, where the limits agree but the value at the point differs. A step function has jumps. Changing the value of a continuous bounded variation function at an interior point by \(\delta\) produces a removable discontinuity and increases the variation by \(2|\delta|\); at an endpoint the increase is \(|\delta|\). The old slogan that every discontinuity is a jump is therefore too strong.

## The algebra of variation

**Proposition.** Let \(f, g \in BV[a,b]\) and let \(c \in \mathbb{R}\). Then

\[
V_a^b(f+g) \le V_a^b(f) + V_a^b(g), \qquad V_a^b(cf) = |c|\,V_a^b(f).
\]

*Proof.* For every partition and every index \(i\),

\[
|(f+g)(x_i) - (f+g)(x_{i-1})|
\le |f(x_i)-f(x_{i-1})| + |g(x_i)-g(x_{i-1})|.
\]

Summing and taking suprema gives the first inequality. The second follows from \(|c|\) factoring out of every sum. \(\square\)

**Products.** If \(f, g \in BV[a,b]\), then \(fg \in BV[a,b]\), and

\[
V_a^b(fg) \le \sup_{[a,b]} |f| \, V_a^b(g) + \sup_{[a,b]} |g| \, V_a^b(f).
\]

*Proof.* On each subinterval,

\[
|f(x_i)g(x_i) - f(x_{i-1})g(x_{i-1})|
\le |f(x_i)|\,|g(x_i)-g(x_{i-1})| + |g(x_{i-1})|\,|f(x_i)-f(x_{i-1})|.
\]

Summing and bounding the values of \(f\) and \(g\) by their suprema gives the claim. \(\square\)

Boundedness of both factors is not enough. Take \(f = 1\) and \(g(x) = x\sin(1/x)\) with \(g(0)=0\) on \([0,1]\). Both functions are bounded, but \(g\) is not of bounded variation by the counterexample above, and \(fg = g\) is not either. The product theorem needs both factors in \(BV\), not merely bounded.

**Riemann-Stieltjes integration.** If \(f\) is continuous and \(g\) has bounded variation on \([a,b]\), then the Riemann-Stieltjes integral

\[
\int_a^b f \, dg
\]

exists. The bounded variation of the integrator is a sufficient condition, and it is the standard hypothesis because it controls the sums against every continuous integrand. It is not necessary for a particular integrand: if \(f \equiv 0\), the integral is \(0\) against any integrator \(g\). A statement that the integrator "must" have bounded variation is therefore wrong unless it is quantified over all continuous integrands.

**Norm and completeness.** The total variation is a seminorm: it vanishes on constants. Adding the value at the left endpoint gives a norm,

\[
\|f\|_{BV} = |f(a)| + V_a^b(f).
\]

The space \(BV[a,b]\) with this norm is complete. To see the idea, let \((f_n)\) be a Cauchy sequence. For every \(x\),

\[
|f_n(x) - f_m(x)| \le |f_n(a)-f_m(a)| + V_a^b(f_n-f_m) = \|f_n-f_m\|_{BV},
\]

so the sequence converges uniformly to a function \(f\). For any fixed partition \(P\),

\[
S_P(f) = \lim_{n \to \infty} S_P(f_n) \le \sup_n V_a^b(f_n) < \infty,
\]

so \(f \in BV[a,b]\). The same estimates give \(\|f_n - f\|_{BV} \to 0\). The details are a standard completeness argument, and the conclusion is that \(BV[a,b]\) is a Banach space.

The space contains every monotone function, every Lipschitz function and every function that is piecewise monotone with finitely many pieces. It is the natural class of integrators for the Riemann-Stieltjes integral and the class in which the Jordan decomposition replaces a derivative by a difference of monotone functions.

**Misconception.** Bounded variation is not the same as boundedness, and it is not the same as continuity. The function \(x\sin(1/x)\) is bounded and continuous but not of bounded variation. A step function is of bounded variation but not continuous. The property that is equivalent to bounded variation is the existence of a decomposition into two increasing functions, and that is a statement about the oscillation of the graph at every scale, not about its values or its continuity.


## Connections and related ideas

Bounded variation sits between monotone functions and absolutely continuous functions. A function is absolutely continuous exactly when it is the integral of its derivative, and every such function has bounded variation. Every function of bounded variation is the difference of two monotone functions. The variation norm makes \(BV[a,b]\) a Banach space, and the Riemann-Stieltjes integral uses it as the natural class of integrators. The Cantor function is the standard warning: it is continuous and monotone, hence of bounded variation, but it is not absolutely continuous, so bounded variation alone does not give the fundamental theorem of calculus.
