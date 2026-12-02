# Quotient Topology

**Quotient topology:** For a surjection $q:X\to Y$ where $Y=X/\sim$ collects equivalence classes, a set $U$ in $Y$ is open exactly when its preimage $q^{-1}(U)$ is open in $X$. It is the finest topology making $q$ continuous.

## Worked: the circle from an interval

Glue the endpoints of $X=[0, 1]$ by $0\sim 1$:

1. Points strictly inside map to singletons; the class $\{0, 1\}$ becomes one point $p$.
2. A neighbourhood of $p$ pulls back to $[0, e)$ union $(1-e, 1]$ for some small $e$, open in the class direction at both ends.
3. Sending $t$ to the angle $2\pi t$ matches these neighbourhoods with arcs around the circle.

So the quotient $X/\sim$ is homeomorphic to $S^1$: glueing endpoints closes the interval into a loop.

## Worked: the quotient map is continuous

Check $q:X\to X/\sim$ against the definition:

1. Take any open $U$ in the quotient $X/\sim$.
2. By the defining rule, $q^{-1}(U)$ is open in $X$ exactly when $U$ counts as open.
3. Hence preimages of opens are open, which is continuity.

So $q$ is continuous by construction: the topology on $Y$ is chosen as the finest one making $q$ continuous.

## When the quotient is not Hausdorff

Collapse the non-closed set $(0, 1]$ inside $X=[0, 2]$ to a point $p$:

1. The class $p$ has neighbourhoods pulling back to opens containing all of $(0, 1]$.
2. Any such neighbourhood also reaches toward 0, so every neighbourhood of $p$ meets every neighbourhood of the class $\{0\}$.
3. Thus $p$ and $\{0\}$ admit no disjoint neighbourhoods: the quotient is not Hausdorff.

So quotients of nice spaces can be badly behaved: collapsing a non-closed set destroys separation.

## Theorem

**Theorem.** Let $q : X \to Y$ be surjective. Then $q$ is a quotient map iff $U \subseteq Y$ is open exactly when $q^{-1}(U)$ is open in $X$. In that case, for any space $Z$ and any continuous $f : X \to Z$ constant on fibres of $q$, there is a unique continuous $\bar f : Y \to Z$ with $f = \bar f \circ q$.

## Proof

The first sentence is the definition. For the universal property, define $\bar f(y) = f(x)$ for any $x \in q^{-1}(y)$; constancy on fibres makes this well defined. For continuity, let $W \subseteq Z$ be open. Then
$$ q^{-1}(\bar f^{-1}(W)) = f^{-1}(W), $$
which is open by continuity of $f$. Since $q$ is a quotient map, $\bar f^{-1}(W)$ is open in $Y$. Uniqueness follows from surjectivity of $q$. $\square$

## Worked example

Show that $[0,1]/\{0,1\} \cong S^1$.

**Step 1.** Define $q(t) = e^{2\pi i t}$. It is continuous and surjective onto $S^1$.

**Step 2.** Its fibres are singletons for $t \in (0,1)$ and the pair $\{0,1\}$.

**Step 3.** $[0,1]$ is compact and $S^1$ is Hausdorff, so $q$ is a closed map, hence a quotient map; by the universal property the induced bijection $[0,1]/\{0,1\} \to S^1$ is continuous, and a continuous bijection from a compact space to a Hausdorff space is a homeomorphism.

**Answer.** The circle is the interval with its endpoints identified.

**Check.** A small interval around $0.99$ and one around $0.01$ glue into one neighbourhood of the identified point, which is exactly what the quotient topology does.

### Counterexample

Quotients of Hausdorff spaces need not be Hausdorff. Take $X = \mathbb{R}\times\{0,1\}$ with the product of the usual topology and the discrete two-point topology, and identify $(x,0)\sim(x,1)$ for every $x \ne 0$, leaving the two copies of $0$ distinct. The quotient is the line with two origins. The two origins have no disjoint neighbourhoods, because any neighbourhood of either contains an interval $(-\varepsilon,\varepsilon)$ minus a point, and those overlap. So a Hausdorff space can have a non-Hausdorff quotient.
