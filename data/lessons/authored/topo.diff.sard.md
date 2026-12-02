# Sard's theorem

Sard's theorem says the set of critical values of a smooth map has measure zero. Its dimension is bounded by the dimension of the source minus one.

## The dimension bound

For a smooth map from an \(m\)-manifold to an \(n\)-manifold, the critical values have dimension at most \(m - 1\). A smooth real-valued function on a surface has critical values of dimension at most one.

## Codimension

The critical set has codimension at least one in the source when the map is not constant on a component. That codimension is what makes the critical values negligible.

## Measure zero

The critical values form a set of measure zero in the target. Almost every regular value is therefore not critical, which is why transversality arguments start from Sard.

To check your understanding, subtract one from the source dimension, compute the codimension and state the measure.

Sard turns a dimension count into a genericity statement.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (Sard).** Let $f \colon U \to \mathbb{R}^m$ be $C^k$ on an open $U \subset \mathbb{R}^n$ with $k > \max(n - m, 0)$. Then the set of critical values $f(C)$, where $C$ is the set of points where $df$ has rank below $m$, has Lebesgue measure zero in $\mathbb{R}^m$.

## Proof

The argument is by induction on $n$, splitting $C$ into the points where all partial derivatives of order up to $k$ vanish and its complement. On the complement, the map is locally $(k-1)$-times differentiable with a smaller critical set after a change of coordinates, so induction on $k$ applies. On the first set, a Taylor estimate shows the image of a small cube of side $h$ lies in a cube of side $O(h^k)$, and summing the resulting volumes over a grid gives total measure $O(h^{k-n+1}) \to 0$ when $k > n - m$. Both parts together give measure zero.

## Worked example

Let $f \colon \mathbb{R} \to \mathbb{R}$, $f(x) = x^2$.

**Step 1.** $f'(x) = 2x$ vanishes only at $x = 0$, so $C = \{0\}$.

**Step 2.** The critical value is $f(0) = 0$.

**Answer.** $f(C) = \{0\}$ has measure zero, as the theorem predicts.

**Check.** The regular values are all $y > 0$; at each such $y$ the preimage $\{\pm\sqrt{y}\}$ consists of two points where $f' \ne 0$, consistent with the inverse function theorem.

### Counterexample

The smoothness hypothesis cannot be weakened to $C^1$. Whitney constructed a $C^1$ function $f \colon \mathbb{R}^2 \to \mathbb{R}$ whose critical set contains a curve and whose critical values contain a nonzero interval, so $f(C)$ has positive measure. Differentiability alone does not control the size of the image of the critical set; Sard's theorem needs enough derivatives for the Taylor estimate, which is why the hypothesis is $k > \max(n-m, 0)$.
