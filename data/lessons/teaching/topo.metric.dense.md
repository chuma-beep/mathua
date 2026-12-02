# Dense Sets and Separability

**Dense set:** A subset $D$ of a space $X$ is dense when its closure is all of $X$, equivalently when every nonempty open set meets $D$. A space is separable when it has a countable dense subset.

## Meeting every open set

Density is a covering condition: no open set can avoid $D$ entirely. It does not require $D$ to contain its limit points, so a dense set can be open, closed, or neither. The rationals are dense in the reals, and so are the irrationals: each meets every interval.

## Worked: the rationals are dense

1. Take any open interval $(a, b)$ with $a < b$.
2. Between any two reals there is a rational, so choose $q$ in $(a, b)$.
3. Thus every nonempty open interval meets $\mathbb{Q}$, which is exactly density.

The same argument shows that $\mathbb{Q}$ is countable, so $\mathbb{R}$ is separable. A countable dense subset is a small skeleton that still touches every open region.

## Separable spaces

Separability is a countability axiom: it rules out spaces too large to be approximated by a countable set. $\mathbb{R}^n$ is separable because the points with rational coordinates are countable and dense. An uncountable discrete space is not separable, since the only dense subset is the whole space.

## Theorem

**Theorem.** For $D \subseteq X$ in a metric space, the following are equivalent: (i) $D$ is dense, that is $\overline{D}=X$; (ii) every nonempty open set meets $D$; (iii) every point of $X$ is the limit of a sequence from $D$.

## Proof

(i) $\Rightarrow$ (ii): if $U$ is nonempty and open, pick $x \in U$ and $r>0$ with $B(x,r)\subseteq U$. Since $x \in \overline{D}$, the ball $B(x,r)$ meets $D$, hence so does $U$.

(ii) $\Rightarrow$ (iii): given $x$ and $n$, the ball $B(x,1/n)$ is nonempty open, so choose $d_n \in D \cap B(x,1/n)$. Then $d(x,d_n)<1/n$, so $d_n \to x$.

(iii) $\Rightarrow$ (i): if $x$ is a limit of points of $D$, then every ball around $x$ contains a point of $D$, so $x \in \overline{D}$. $\square$

Note where choice is used: one point is selected from each ball, which for metric spaces is a countable choice and harmless.

## Worked example

Show that the dyadic rationals $D=\{m/2^k : m \in \mathbb{Z},\ k \ge 0\}$ are dense in $\mathbb{R}$.

**Step 1.** Given $x \in \mathbb{R}$ and $n$, we want $d \in D$ with $|x-d|<1/n$.

**Step 2.** Choose $k$ with $2^k > n$ and let $m$ be the integer nearest to $2^k x$. Then $|2^k x - m| \le 1/2$.

**Step 3.** Divide by $2^k$: $|x - m/2^k| \le 1/2^{k+1} < 1/(2n) < 1/n$.

**Answer.** Every real is a limit of dyadic rationals, so $D$ is dense.

**Check.** The same argument with any integer base $b \ge 2$ gives a dense set, and with $b=10$ it reproduces the truncating decimal expansions.

### Counterexample

In an uncountable set with the discrete metric, the only dense subset is the whole space: a singleton $\{x\}$ is already open, so $\overline{\{x\}}=\{x\} \ne X$. Density is therefore not a size condition on $D$ alone; it depends on how many open sets the topology provides.
