# The Svarc-Milnor lemma

The Švarc–Milnor lemma says a group acting properly and cocompactly by isometries on a geodesic space is finitely generated and quasi-isometric to that space.

## The orbit map

Choose a basepoint in the space. The map sending a group element to its translate of that point is a quasi-isometry when the action is proper and cocompact.

## The orbit count

Cocompactness means the quotient by the action is compact. The space is then a union of finitely many translates of a compact fundamental domain.

## Consequences

The group is finitely generated and has the same growth degree as the space. Hence the fundamental group of a compact manifold is quasi-isometric to its universal cover.

To check your understanding, choose a basepoint, read cocompactness and infer finite generation.

Švarc–Milnor links group actions to large-scale geometry.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Švarc–Milnor lemma).** Let $G$ act on a proper geodesic metric space $X$ by isometries, properly discontinuously and cocompactly. Then $G$ is finitely generated, and for any basepoint $x_0 \in X$ the map $g \mapsto g x_0$ is a quasi-isometry from $G$ with a word metric to $X$.

## Proof

Because the action is cocompact, there is a compact $K$ with $GK = X$, and because $X$ is proper and $K$ is compact, $K$ has finite diameter $D$. Put $x_0 \in K$; then every $x \in X$ is within $D$ of some $g x_0$, which gives the covering condition with constant $D$.

Let $S = \{g \in G : d(g x_0, x_0) \le 2D + 1\}$. This set is finite: it is the set of group elements moving $x_0$ into the ball of radius $2D+1$, and the action is proper, so only finitely many group elements do that. It generates $G$: for $g \in G$, join $x_0$ to $g x_0$ by a geodesic and subdivide it into segments of length at most $1$. Each point of the geodesic lies within $D$ of some $h_i x_0$, so consecutive $h_i$ satisfy $d(h_i x_0, h_{i+1} x_0) \le 2D + 1$, hence $h_i^{-1}h_{i+1} \in S$, and $g$ is a product of at most $\lceil d(x_0, gx_0)\rceil$ elements of $S$.

Upper bound: the same argument shows $\ell_S(g) \le \lceil d(x_0, g x_0) \rceil$, so $d_X(x_0, gx_0) \ge \ell_S(g) - 1$. Lower bound: each generator moves $x_0$ by at most $2D+1$, so $d_X(x_0, gx_0) \le (2D+1)\ell_S(g)$. Together, $\ell_S(g) - 1 \le d_X \le (2D+1)\ell_S(g)$, which is the quasi-isometry inequality.

## Worked example

Take $G = \mathbb{Z}$ acting on $X = \mathbb{R}$ by translation.

**Step 1.** The action is by isometries: $|(x+n) - (y+n)| = |x-y|$.

**Step 2.** It is cocompact: $X = \bigcup_{n} [n, n+1]$, and $[0,1]$ is compact, so $K = [0,1]$ works with $D = 1$.

**Step 3.** It is proper: if a compact set $K$ meets $K + n$, then $|n| \le \operatorname{diam} K$, so only finitely many $n$ do.

**Step 4.** The generating set is $S = \{n : |n| \le 2\cdot 1 + 1 = 3\} = \{-3,-2,-1,0,1,2,3\}$, which generates $\mathbb{Z}$. Concretely with basepoint $0$, $d(0, n) = |n|$ and $\ell_S(n) = \lceil |n|/3 \rceil$.

**Answer.** $\mathbb{Z}$ is finitely generated and quasi-isometric to $\mathbb{R}$, with the two inequalities $\ell_S(n) - 1 \le |n| \le 3\ell_S(n)$.

**Check.** For $n = 6$: $\ell_S = 2$ using $3 + 3$, and $2 - 1 \le 6 \le 6$ holds. For $n = 1$: $\ell_S = 1$ and $0 \le 1 \le 3$.

### Counterexample

Cocompactness cannot be dropped. Let $\mathbb{Z}$ act on $X = \mathbb{R}^2$ by translation along the first coordinate, $n \cdot (x,y) = (x+n, y)$. The action is by isometries and is proper, but it is not cocompact: the orbits are the horizontal lines, and the quotient is the interval $[0,1]$ crossed with $\mathbb{R}$, which is not compact because the second coordinate is unbounded. The conclusion fails: $\mathbb{Z}$ is not quasi-isometric to $\mathbb{R}^2$, since their growth is linear versus quadratic and their ends are $2$ versus $1$. So properness alone does not give a quasi-isometry; the compact fundamental domain is what pins the group to the whole space.
