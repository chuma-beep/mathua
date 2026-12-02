# Torus knots

A torus knot winds \(p\) times around one circle of the torus and \(q\) times around the other. Coprime parameters give a knot rather than a link.

## Winding

The torus knot \(T(p,q)\) winds \(p\) times around one circle of the torus and \(q\) times around the other. Coprime parameters give a single component rather than a link.

## Crossing number

The crossing number is \(pq - \max(p,q)\). The cinquefoil \(T(2,5)\) has \(10 - 5 = 5\) crossings.

## Genus

The genus is \((p-1)(q-1)/2\). For \(T(2,5)\) the genus is two.

To check your understanding, read the two winding numbers, multiply the parameters and multiply the shifted parameters.

Two coprime integers encode a torus knot completely.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem.** For coprime $p, q \ge 2$ the torus knot $T(p,q)$ is the closure of the $p$-braid
$(\sigma_1\sigma_2\cdots\sigma_{p-1})^{q}$, has genus
$$g(T(p,q)) = \frac{(p-1)(q-1)}{2},$$
and is nontrivial.

## Proof

*Braid description.* Wind a strand $q$ times in the longitudinal direction and $p$ times in the
meridional direction on the standard torus; cutting the torus open along a meridian gives $p$
strands with $q$ crossings of each neighbouring pair, which is precisely the braid
$(\sigma_1\cdots\sigma_{p-1})^q$ closed up.

*Genus.* Apply Seifert's algorithm to that braid closure. Its $p$ strands give $p$ Seifert circles,
so $s = p$, and it has $c = q(p-1)$ crossings. Seifert's formula gives
$$g = \frac{c - s + 1}{2} = \frac{q(p-1) - p + 1}{2} = \frac{(p-1)(q-1)}{2}.$$

*Nontriviality.* For $p, q \ge 2$ the product $(p-1)(q-1) \ge 1$, so $g \ge 1/2$; since $g$ is a
nonnegative integer and the genus of the unknot is $0$, $T(p,q)$ is not the unknot. Coprimality
matters: if $d = \gcd(p,q) > 1$ the curve closes up after $p/d$ meridional turns and gives $d$
parallel copies, not a knot. $\blacksquare$

## Worked example

Describe $T(3,4)$.

**Step 1.** Braid: the closure of $(\sigma_1\sigma_2)^4$ in the $3$-braid group.

**Step 2.** Crossings: $c = q(p-1) = 4 \cdot 2 = 8$.

**Step 3.** Genus: $g = (3-1)(4-1)/2 = 3$.

**Step 4.** Degree of the Alexander polynomial is $2g = 6$.

**Answer.** $T(3,4)$ has a $3$-strand, $8$-crossing diagram, genus $3$, and $\deg\Delta = 6$.

**Check.** The crossing number formula $c(T(p,q)) = \min\{p(q-1), q(p-1)\}$ gives
$\min\{3\cdot 3, 4\cdot 2\} = 8$, matching the braid count; for $T(2,3)$ it gives
$\min\{2\cdot 2, 3\cdot 1\} = 3$, the trefoil.

### Counterexample

$T(2,2)$ is not a knot at all: with $p = q = 2$ the two strands of the $2$-braid $\sigma_1^2$ are
parallel circles, so the closure is a two-component link, the Hopf link. The coprime hypothesis is
what makes the closure one component, and dropping it changes the object rather than its genus.
