# The open mapping theorem

The open mapping theorem says a surjective bounded operator between Banach spaces sends open sets to open sets. It is the source of bounded inverses.

## Open maps

A map is open when the image of every open set is open. The theorem applies to a bounded linear \(T : X \to Y\) that is onto, with \(X\) and \(Y\) Banach. Multiplication by the matrix with diagonal entries 2 and 3 on \(\mathbb{R}^2\) is open, and it maps the unit disc onto an ellipse.

## Surjective operators

Surjectivity is not decorative. The identity from \((C[0,1], \|\cdot\|_\infty)\) to \((C[0,1], \|\cdot\|_1)\) is bounded and bijective, yet it is not open, because the target space with the \(L^1\) norm is not complete. The theorem does not apply there.

## Bounded inverses

A bijective bounded operator between Banach spaces has a bounded inverse. The openness gives a radius \(r\) such that the image of the unit ball contains the ball of radius \(r\). The inverse is then bounded by \(1/r\).

The theorem converts surjectivity into a statement about open sets, and bounded inversion follows from that statement.

## Theorem (Open mapping theorem)

A bounded linear surjection $T : X \to Y$ between Banach spaces is an open map: the image of every open set is open.

## Proof

It suffices to show $T$ maps the unit ball onto a set containing a ball about $0$, since translation and scaling then handle every open set. Let $B$ be the unit ball of $X$. By surjectivity and Baire's theorem applied to $Y = \bigcup_n \overline{T(nB)}$, some $\overline{T(nB)}$ has interior, so $\overline{T(B)}$ contains a ball $B(0, \delta)$. A nested-series argument upgrades this to $T(B) \supseteq B(0, \delta/2)$: given $y$ with $\|y\| < \delta/2$, choose $x_1 \in \frac12 B$ with $\|y - Tx_1\| < \delta/4$, then $x_2 \in \frac14 B$ correcting the remainder, and so on; the sum $x = \sum x_n$ converges with $\|x\| < 1$ and $Tx = y$.

## Worked example

Check the conclusion for $T : \mathbb{R}^2 \to \mathbb{R}$, $T(x_1,x_2) = x_1$.

**Step 1.** $T$ is bounded with norm $1$ and is surjective.

**Step 2.** The image of $B(0,1)$ is $(-1,1)$, which contains $B(0, 1/2)$.

**Step 3.** By the theorem every open set maps to an open set, and indeed $T$ is the projection onto a coordinate.

**Answer.** $T$ is open, and the image of the unit ball contains the ball of radius $1/2$.

**Check.** For any $t \in (-1,1)$ the point $(t,0)$ lies in the unit ball and maps to $t$, so the image is exactly $(-1,1)$.

### Counterexample

Completeness is required, and so is surjectivity. Let $X$ be the space of finitely supported sequences with the sup norm and $T$ the inclusion into $c_0$; $T$ is bounded and injective but not surjective, and its image of the unit ball contains no ball: for small $\varepsilon$ the sequence $(\varepsilon/2, \varepsilon/2, \ldots)$ with infinitely many nonzero terms lies in $c_0$ but not in the image. Nothing in the argument survives the missing completeness.
