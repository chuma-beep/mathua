# The uniform boundedness principle

The uniform boundedness principle turns pointwise bounds on a family of operators into a uniform bound on their norms. It needs completeness and it rests on Baire category.

## Pointwise bounds

Let \(T_\alpha\) be bounded operators from a Banach space \(X\) to a normed space \(Y\). If \(\sup_\alpha \|T_\alpha x\| < \infty\) for each \(x\), then \(\sup_\alpha \|T_\alpha\| < \infty\). The hypothesis is pointwise, and the conclusion is uniform over the whole space.

## The Baire argument

The sets \(F_n = \{x : \sup_\alpha \|T_\alpha x\| \le n\}\) are closed and cover \(X\). Baire category gives one \(F_n\) with nonempty interior, so a ball of radius \(r\) is bounded by \(n\). Scaling moves the ball to the origin and gives the norm bound \(2n/r\).

## Families of operators

The Fourier partial sums \(S_N\) on \(C[0,1]\) have norms growing like \(\log N\). If \(\sup_N |S_N f(0)|\) were finite for every continuous \(f\), the principle would bound the norms. Since the norms are unbounded, some continuous function has a divergent Fourier series at the origin. The principle supplies that existence without naming the function.

A pointwise bound is weaker than it looks, and completeness upgrades it to a bound on the norms.

## Theorem (Banach–Steinhaus, uniform boundedness principle)

Let $X$ be a Banach space, $Y$ a normed space, and $\mathcal{F}$ a family of bounded linear maps $X \to Y$. If $\sup_{T \in \mathcal{F}}\|Tx\| < \infty$ for each $x \in X$, then $\sup_{T}\|T\| < \infty$.

## Proof

Let $A_n = \{x : \sup_T \|Tx\| \le n\}$. Each $A_n$ is closed, being an intersection of the closed sets $\{x : \|Tx\| \le n\}$. Since every $x$ lies in some $A_n$, the union is $X$, and by Baire's theorem some $A_N$ has nonempty interior. So there is a ball $B(x_0, r) \subseteq A_N$. For $\|u\| \le 1$ and any $T$, $\|Tu\| \le \frac{1}{r}\left(\|T(x_0 + ru)\| + \|Tx_0\|\right) \le \frac{2N}{r}$, so $\|T\| \le 2N/r$ uniformly.

## Worked example

Apply the principle to the functionals $\varphi_n(f) = n\int_0^{1/n} f(t)\,dt$ on $C[0,1]$.

**Step 1.** $|\varphi_n(f)| \le n \cdot \frac{1}{n}\|f\|_\infty = \|f\|_\infty$, so each $\varphi_n$ has norm $1$.

**Step 2.** For each fixed $f$ the values are bounded by $\|f\|_\infty$, consistent with pointwise boundedness.

**Step 3.** The uniform bound is $1$, matching the conclusion.

**Answer.** The family is uniformly bounded with $\sup_n\|\varphi_n\| = 1$.

**Check.** At $f \equiv 1$, $\varphi_n(f) = 1$ for every $n$, so the bound is attained and the principle is sharp here.

### Counterexample

Completeness of the domain is essential. On the space of finitely supported sequences with the sup norm, which is incomplete, let $\varphi_n(x) = n x_n$. For each fixed $x$ only finitely many coordinates are nonzero, so $|\varphi_n(x)|$ is eventually zero and the family is pointwise bounded, yet $\|\varphi_n\| = n$ is unbounded. The missing limits are what allow the norms to escape.
