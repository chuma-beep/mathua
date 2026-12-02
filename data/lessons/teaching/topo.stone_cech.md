# Stone-Cech Compactification

**Stone-Cech compactification:** For Tychonoff $X$, the largest compactification $\beta X$: every continuous $f:X\to K$ into compact Hausdorff $K$ extends uniquely to $\beta X$. For discrete $X$, points of $\beta X$ are ultrafilters.

## Worked: the universal property

Extend $f:\mathbb{N}\to[0, 1]$ to $\beta\mathbb{N}$:

1. $\mathbb{N}$ is discrete, hence Tychonoff, so $\beta\mathbb{N}$ exists with $\mathbb{N}$ dense in it.
2. $[0, 1]$ is compact Hausdorff, so universality hands a unique continuous extension $F:\beta\mathbb{N}\to[0, 1]$.
3. Uniqueness follows from density: two extensions agreeing on $\mathbb{N}$ agree everywhere.

So $\beta X$ is largest in the sense that all maps to compact Hausdorff spaces factor through it.

## Worked: growth of beta N

Describe the remainder $\mathbb{N}^*=\beta\mathbb{N}$ minus $\mathbb{N}$:

1. Free ultrafilters on $\mathbb{N}$ are the new points; principal ultrafilters are the old integers.
2. The remainder is nonempty, compact, and huge: $\beta\mathbb{N}$ has doubly-exponentially many points.
3. Hence $\beta\mathbb{R}$ is even larger, and neither is metrizable.

So Stone-Cech compactifications are enormous: a countable space grows a vast corona.

## Worked: who gets compactified

Test which spaces admit a Hausdorff compactification:

1. If $X$ sits inside some compact Hausdorff $K$, it inherits complete regularity from $K$.
2. Conversely every Tychonoff $X$ embeds in its own $\beta X$.
3. Hence completely regular (Tychonoff) is exactly the embeddability condition.

So Tychonoff means compactifiable: $\beta X$ is the universal compact Hausdorff home.

## Theorem

**Theorem.** Every topological space $X$ has a Stone-Cech compactification $\beta X$: a compact Hausdorff space together with a dense embedding $X \to \beta X$ such that every continuous map $f : X \to K$ into a compact Hausdorff space $K$ extends uniquely to a continuous $\bar f : \beta X \to K$.

## Proof

Let $\mathcal{C}$ be the set of continuous maps $f : X \to [0,1]$, and define

$$\beta X = \overline{\Phi(X)} \subseteq [0,1]^{\mathcal{C}}, \qquad \Phi(x) = (f(x))_{f \in \mathcal{C}}.$$

The cube is compact Hausdorff by Tychonoff, so its closure $\beta X$ is compact Hausdorff. The map $\Phi$ is continuous because each coordinate is, and it is injective and a homeomorphism onto its image whenever $X$ is completely regular; for a general $X$ one first passes to the completely regular quotient, and the embedding statement is taken in that sense.

Given $f : X \to K$ with $K$ compact Hausdorff, embed $K$ in a cube $[0,1]^{\mathcal{J}}$. Each coordinate $f_j$ is a map to $[0,1]$, hence one of the coordinates of $\Phi$, so there is a projection $\pi_j$ with $\pi_j \circ \Phi = f_j$. The product map $\pi : [0,1]^{\mathcal{C}} \to [0,1]^{\mathcal{J}}$ is continuous, and $\bar f = \pi \mid_{\beta X}$ extends $f$ and lands in $\overline{\pi(\Phi(X))} = \overline{f(X)} \subseteq K$. Uniqueness holds because two extensions agree on the dense subset $\Phi(X)$ and $K$ is Hausdorff.

## Worked example

Take $X = \mathbb{N}$ with the discrete topology and describe $\beta\mathbb{N}$.

**Step 1.** A function $f : \mathbb{N} \to [0,1]$ is just a bounded sequence, and every bounded sequence has a limit along any ultrafilter on $\mathbb{N}$, by compactness of $[0,1]$.

**Step 2.** So the points of $\beta\mathbb{N} \setminus \mathbb{N}$ correspond exactly to the free ultrafilters on $\mathbb{N}$: a free ultrafilter $\mathcal{U}$ sends $f$ to the unique $L$ such that every neighbourhood of $L$ contains $f(A)$ for some $A \in \mathcal{U}$.

**Step 3.** Hence a bounded sequence $(a_n)$ extends to $\beta\mathbb{N}$ by setting $\bar f(\mathcal{U}) = \lim_{\mathcal{U}} a_n$, and the extension is continuous because each coordinate is.

**Answer.** $\beta\mathbb{N}$ is the space of ultrafilters on $\mathbb{N}$ with the Stone topology, and $\mathbb{N}$ sits inside it as the principal ultrafilters. Every bounded sequence extends to it, and two sequences with the same limit along every free ultrafilter are equal.

**Check.** A sequence that converges in the ordinary sense has the same limit along every free ultrafilter, so its extension is constant on $\mathbb{N}^* = \beta\mathbb{N}\setminus\mathbb{N}$, which is the statement that ordinary convergence is the degenerate case of ultrafilter convergence.

### Counterexample

The Stone-Cech compactification is not the one-point compactification. For $X = \mathbb{N}$, the one-point compactification $\alpha\mathbb{N}$ is homeomorphic to $\{0\} \cup \{1/n : n \ge 1\}$, adding a single point. The Stone-Cech compactification $\beta\mathbb{N}$ has remainder $\mathbb{N}^*$ of cardinality $2^{2^{\aleph_0}}$: there are that many free ultrafilters, and distinct free ultrafilters give distinct points because they are separated by a bounded function. So $\lvert \beta\mathbb{N} \rvert = 2^{2^{\aleph_0}} \neq \lvert \alpha\mathbb{N} \rvert = \aleph_0$, and the two compactifications are not homeomorphic.
