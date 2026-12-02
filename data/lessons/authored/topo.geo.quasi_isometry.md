# Quasi-isometries

A quasi-isometry distorts distances by a bounded additive and multiplicative error. It is the right equivalence for large-scale geometry, and it preserves growth degree.

## The distortion constants

A quasi-isometry satisfies \(d(x,y)/C - D \le d(fx,fy) \le C d(x,y) + D\). The multiplicative constant \(C\) and the additive constant \(D\) are the two parameters.

## Abelian dimensions

The groups \(\mathbb{Z}^n\) and \(\mathbb{Z}^m\) are quasi-isometric exactly when \(n = m\). Growth degree distinguishes them.

## Comparing metrics

The word metric and the Euclidean metric on \(\mathbb{Z}^n\) are quasi-isometric. Their distance ratio is bounded above and below by constants independent of the point.

To check your understanding, count the constants, compare the dimensions and bound the ratio.

Quasi-isometry forgets bounded detail and keeps dimension.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (quasi-isometry is an equivalence relation).** A map $f : X \to Y$ between metric spaces is a quasi-isometry if there are constants $A \ge 1$, $B \ge 0$ with
$$\tfrac{1}{A} d_X(x,x') - B \le d_Y(fx, fx') \le A d_X(x,x') + B$$
and a constant $C$ such that every point of $Y$ is within $C$ of $f(X)$. Then quasi-isometry is reflexive, symmetric and transitive on metric spaces.

## Proof

Reflexivity: the identity has $A = 1$, $B = 0$, $C = 0$. Symmetry: if $f$ is a quasi-isometry with constants $A, B, C$, choose for each $y \in Y$ a point $g(y) \in X$ with $d_Y(y, f(g(y))) \le C$, which is possible by the covering condition. Then $d_Y(y, y') \le d_Y(y, fg(y)) + d_Y(fg(y), fg(y')) + d_Y(fg(y'), y') \le 2C + A d_X(g(y),g(y')) + B$, so $d_X(g(y),g(y')) \ge \tfrac{1}{A}d_Y(y,y') - \tfrac{2C+B}{A}$; the other inequality comes from $d_Y(fx,fx') \le A d_X + B$ applied to $x = g(y)$, and $g(Y)$ is within $B + C$ of $X$ because $f$ is coarsely surjective and $f(g(y))$ is close to $y$. Transitivity: if $f : X \to Y$ and $h : Y \to Z$ have constants $(A_1,B_1,C_1)$ and $(A_2,B_2,C_2)$, then $h \circ f$ has $A = A_1A_2$ and $B = A_2B_1 + B_2$, and any point of $Z$ is within $C_2$ of $h(Y)$ and hence within $C_2 + A_2C_1 + B_2$ of $h(f(X))$.

## Worked example

Show that $\mathbb{Z}$ with the usual metric is quasi-isometric to $\mathbb{R}$.

**Step 1.** Let $f : \mathbb{Z} \to \mathbb{R}$ be the inclusion. For $m, n \in \mathbb{Z}$, $d_{\mathbb{R}}(fm, fn) = |m-n| = d_{\mathbb{Z}}(m,n)$, so $A = 1$ and $B = 0$ work.

**Step 2.** For the reverse direction, let $g : \mathbb{R} \to \mathbb{Z}$ round to the nearest integer: $|g(x) - x| \le 1/2$.

**Step 3.** Then $|g(x) - g(y)| \le |x - y| + 1$, so $g$ is a quasi-isometry with $A = 1$, $B = 1$.

**Step 4.** Every real number is within $1/2$ of an integer, so the covering constant is $C = 1/2$.

**Answer.** $\mathbb{Z}$ and $\mathbb{R}$ are quasi-isometric, with constants $(1, 1, 1/2)$ in one direction and $(1,0,1/2)$ in the other.

**Check.** Take $x = 0.4$ and $y = 0.6$: $g(x) = 0$, $g(y) = 1$, so $|g(x)-g(y)| = 1$ while $|x-y| = 0.2$, which respects the upper bound $0.2 + 1$.

### Counterexample

Quasi-isometry does not preserve the topology, only large-scale geometry, and it can collapse infinite sets. The map $f : \mathbb{R} \to \mathbb{Z}$ above is a quasi-isometry, yet it is not continuous, and it sends the open interval $(0,1)$, which is uncountable, into the two-point set $\{0,1\}$. In the other direction, $\mathbb{Z}$ and $\mathbb{Z}^2$ are not quasi-isometric: a quasi-isometry would give $\beta_{\mathbb{Z}}(Cn) \ge \beta_{\mathbb{Z}^2}(n)$ by the growth theorem, but $2Cn + 1 \ge 2n^2 + 2n + 1$ fails for large $n$. So degree of polynomial growth is a quasi-isometry invariant while cardinality and topology are not.
