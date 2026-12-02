# Completely Regular Spaces

**Completely regular:** For each closed $A$ and point $x$ outside $A$, there is a continuous $f:X\to[0, 1]$ with $f(x)=1$ and $f=0$ on $A$. With $T_1$ this is Tychonoff; normal spaces and metric spaces are completely regular.

## Worked: the metric separator

Separate $x$ from closed $A$ in a metric space with distance $d$:

1. Set $f(y)=d(y, A)/(d(y, A)+d(y, x))$; the denominator is positive since $x$ stays off $A$.
2. On $A$ the numerator vanishes, so $f=0$ there; at $x$ the second term vanishes, so $f(x)=1$.
3. Distance functions are continuous, so $f$ is continuous with values in [0, 1].

So metric spaces are completely regular by an explicit ratio formula.

## Worked: products stay Tychonoff

Check a product of Tychonoff spaces:

1. To separate $x=(x_i)$ from closed $A$, find one coordinate $i$ and a basic neighbourhood missing $A$.
2. The factor space gives a separator $g$ on $X_i$ vanishing off that neighbourhood.
3. Compose with the projection $\pi_i$: $f=g$ after $\pi_i$ separates $x$ from $A$ on the product.

So products of completely regular spaces are completely regular; $\mathbb{R}^n$ is Tychonoff.

## Worked: subspaces of compact Hausdorff

Place a Tychonoff $X$ inside a compact Hausdorff space:

1. For each pair $(x, A)$ take the separating function into [0, 1].
2. Assemble all of them into one map from $X$ into a cube $[0, 1]^J$.
3. The map is an embedding, and its closure is compact Hausdorff.

So Tychonoff spaces are exactly the subspaces of compact Hausdorff spaces: complete regularity is the embeddability condition.

## Theorem

**Theorem.** A space $X$ is completely regular (Tychonoff) if for every closed $F$ and every $x \notin F$ there is continuous $f : X \to [0,1]$ with $f(x)=0$ and $f|_{F}=1$. Every normal space is completely regular, and every completely regular space is regular.

## Proof

If $X$ is normal, apply Urysohn's lemma to the disjoint closed sets $\{x\}$ and $F$; this needs $\{x\}$ closed, which holds in a normal space because normality is stated for $T_1$ spaces here.

For the second implication, given closed $F$ and $x \notin F$, take $f$ as in the definition and let $U = f^{-1}([0,1/2))$, $V=f^{-1}((1/2,1])$. These are disjoint open sets containing $x$ and $F$ respectively, which is regularity. $\square$

## Worked example

Separate a point from a closed set in a metric space explicitly.

**Step 1.** Let $X=\mathbb{R}$, $F=\{0\}\cup[1,\infty)$ and $x=1/2$.

**Step 2.** Set $f(t) = \min(1,\,2|t-1/2|)$.

**Step 3.** Then $f(1/2)=0$; on $F$, $|t-1/2| \ge 1/2$ so $f=1$.

**Answer.** $f$ is continuous, vanishes at $x$ and equals $1$ on $F$.

**Check.** The level set $f^{-1}([0,1/2)) = (1/4,3/4)$ is an open neighbourhood of $x$ missing $F$, matching the regularity step of the proof.

### Counterexample

Completely regular does not imply normal. The Sorgenfrey plane is a product of two completely regular spaces, hence completely regular, but as shown in the normality lesson it is not normal. So the separation hierarchy is strict: normal $\Rightarrow$ completely regular $\Rightarrow$ regular, and none of the arrows reverses.
