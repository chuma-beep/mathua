# Urysohn's Lemma

**Urysohn's lemma:** In a normal space $X$, for disjoint closed sets $A,B$ there is a continuous $f:X\to[0, 1]$ with $f=0$ on $A$ and $f=1$ on $B$. Normal spaces have enough continuous functions to separate closed sets numerically.

## Worked: separating two points on the line

Separate $A=\{0\}$ and $B=\{1\}$ in $\mathbb{R}$:

1. On [0, 1] set $f(x)=x$: then $f(0)=0$ and $f(1)=1$ as required.
2. Extend constantly: $f=0$ left of 0 and $f=1$ right of 1, keeping continuity at the joints.
3. The result is continuous on all of $\mathbb{R}$ with the exact prescribed values.

So the lemma holds here by an explicit formula; normality guarantees such functions exist in general.

## Worked: the metric formula

Build the separator in any metric space with distance $d$:

1. Set $g(x)=d(x, A)/(d(x, A)+d(x, B))$; the denominator never vanishes since $A,B$ are disjoint and closed.
2. On $A$ the numerator is 0, so $g=0$; on $B$ the second term is 0, so $g=1$.
3. Distance functions are continuous, hence $g$ is continuous on all of $X$.

So metric spaces are normal with room to spare: the distance ratio writes down the Urysohn function directly.

## When separation fails

Try to separate in a non-normal space:

1. Normality means disjoint closed sets admit disjoint open neighbourhoods first.
2. Without those neighbourhoods there is no room to fit the transitioning values between 0 and 1.
3. Hence the lemma can fail outside normal spaces: normality is the sharp hypothesis.

So Urysohn's lemma characterizes the setting: normal spaces are exactly where closed sets can be separated by continuous functions.

## Theorem

**Theorem (Urysohn's lemma).** Let $X$ be normal, and let $A,B$ be disjoint closed subsets. Then there is a continuous $f : X \to [0,1]$ with $f=0$ on $A$ and $f=1$ on $B$.

## Proof

Let $D = \{k/2^n : 0 \le k \le 2^n,\ n \ge 0\}$ be the dyadic rationals in $[0,1]$. We build open sets $U_d$ with
$$ A \subseteq U_d \subseteq \overline{U_d} \subseteq U_e \quad \text{whenever } d<e, $$
and $U_0 = X\setminus B$, $U_1 = X$, which is possible because normality separates $\overline{U_d}$ from $X\setminus U_e$ at each new dyadic point.

Define $f(x) = \inf\{d \in D : x \in U_d\}$, with $f(x)=1$ if the set is empty. If $x \in A$ then $x \in U_0$, so $f(x)=0$. If $x \in B$ then $x \notin U_0 = X\setminus B$ and, since $U_d \subseteq X\setminus B$ for $d<1$, $f(x)=1$.

Continuity: for $s<t$ in $(0,1)$, the inclusions $U_d \subseteq \overline{U_d}\subseteq U_e$ give
$$ f^{-1}([0,s)) = \bigcup_{d<s} U_d, \qquad f^{-1}((t,1]) = \bigcup_{e>t} (X\setminus \overline{U_e}), $$
both open. Since intervals of these two forms generate the topology of $[0,1]$, $f$ is continuous. $\square$

## Worked example

Construct the Urysohn function for $A=\{0\}$, $B=\{1\}$ in $\mathbb{R}$ by the dyadic recipe.

**Step 1.** $U_0 = \mathbb{R}\setminus\{1\}$, $U_1=\mathbb{R}$.

**Step 2.** $U_{1/2}$ must satisfy $\overline{U_0}\subseteq U_{1/2}\subseteq\overline{U_{1/2}}\subseteq U_1$; take $U_{1/2}=(-\infty,1/2)$.

**Step 3.** Then $f(x)=\inf\{d : x \in U_d\}$ equals $x$ for $x \in [0,1]$.

**Answer.** The construction returns $f(x)=x$ clamped to $[0,1]$, which is the obvious separating function.

**Check.** $f(0)=0$, $f(1)=1$, and $f^{-1}([0,0.3))=(-\infty,0.3)$ is open, as the continuity argument predicts.

### Counterexample

Normality is essential. In the Sorgenfrey plane the antidiagonal point $(x,-x)$ with $x$ irrational and the closed set of rational antidiagonal points cannot be separated by any continuous real-valued function, so no Urysohn function exists. Without normality the lemma fails outright, which is why the hypothesis is stated on the space, not on the pair of closed sets alone.
