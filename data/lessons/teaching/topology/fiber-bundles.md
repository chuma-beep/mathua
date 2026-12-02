# Fiber Bundles

A fiber bundle is a space that looks locally like a product but may twist
globally. It consists of a total space \(E\), a base \(B\), a fiber \(F\), and
a projection \(\pi: E \to B\) such that every \(x \in B\) has a neighborhood
\(U\) with \(\pi^{-1}(U)\) homeomorphic to \(U \times F\) via a
fiber-preserving homeomorphism (a **local trivialization**).

## Local Triviality and Sections

Local triviality means: zoom in anywhere on the base and the bundle is just a
product. A **section** is a continuous map \(s: B \to E\) with
\(\pi \circ s = \mathrm{id}_B\): a continuous choice of one point per fiber.
The cylinder \(S^1 \times [0,1]\) over \(S^1\) admits sections (pick a constant
height). Whether sections exist globally is a first measure of twisting.

A covering space is the special case of discrete fiber.

## Vector Bundles and Twisting

A **vector bundle** has vector-space fibers with linear transition maps; the
tangent bundle \(TM\) of a manifold assigns to each point its tangent space.
The Möbius strip is the nontrivial line bundle over \(S^1\): locally an
interval times an arc, globally given a half-twist, and it admits no
nowhere-zero section. The twist is visible in the transition data, not in any
single trivialization.

## Clutching and the Hopf Fibration

Bundles over spheres are built by **clutching**: glue trivial bundles over the
two hemispheres along the equator with a transition map
\(S^{n-1} \to G\) into the structure group. The Möbius strip is two trivial
interval-bundles over semicircles glued with a flip on one overlap arc.

The showcase is the **Hopf fibration** \(\pi: S^3 \to S^2\) with circle fibers:
write \(S^3 \subset \mathbb{C}^2\) as pairs \((z_1, z_2)\) with
\(|z_1|^2 + |z_2|^2 = 1\) and send \((z_1, z_2)\) to the ratio \(z_1/z_2\) in
\(\mathbb{CP}^1 \cong S^2\). Every fiber is a circle, any two fibers link once,
and the bundle is nontrivial: \(S^3\) is not \(S^2 \times S^1\).

## Theorem

**Theorem.** Let $p : E \to B$ be a fibre bundle with fibre $F$, and let $f_0, f_1 : X \to B$ be homotopic maps. Then the pullback bundles $f_0^*E$ and $f_1^*E$ over $X$ are isomorphic. In particular, a bundle over a contractible base is trivial.

## Proof

A bundle has the homotopy lifting property for all spaces: given $H : X \times [0,1] \to B$ and a lift $\widetilde{H}_0$ of $H(\cdot, 0)$, there is a lift $\widetilde{H}$ of $H$ extending it. Construct the lift locally over a cover of $X$ by sets on which $E$ is trivial, using that over a trivialised product $U \times F$ the lift is just the graph of the $F$-coordinate, then glue the local lifts using a partition of unity and the compactness of $[0,1]$.

Now let $H$ be a homotopy from $f_0$ to $f_1$. The lift of $x \mapsto H(x, t)$ starting at a point $(x, y)$ in $f_0^*E$ produces a map $f_0^*E \to f_1^*E$ covering the identity on $X$, which is a homeomorphism because lifting the reverse homotopy inverts it.

If $B$ is contractible, the identity of $B$ is homotopic to a constant map $c$, so $E \cong \mathrm{id}^*E \cong c^*E \cong B \times F$.

## Worked example

Let $E$ be the Möbius band and $p : E \to S^1$ the projection that collapses each line segment to its midpoint on the circle.

**Step 1.** Over a small arc $U \subseteq S^1$, the preimage $p^{-1}(U)$ is homeomorphic to $U \times (-1,1)$: the band over a short arc is a rectangle.

**Step 2.** The circle is not contractible, so the theorem does not force triviality.

**Step 3.** If the band were trivial, $E \cong S^1 \times (-1,1)$, which is orientable; the Möbius band is not orientable.

**Answer.** $E$ is a nontrivial fibre bundle with fibre $(-1,1)$ over $S^1$.

**Check.** Cutting the band along its centre circle and unrolling gives a rectangle whose ends are glued with a half twist, which is not the product gluing $(x, 0) \sim (x, 1)$.

### Counterexample

A surjective submersion with all fibres diffeomorphic need not be a bundle. The map $p : \mathbb{R} \to \mathbb{R}$, $p(x) = x^2$, is smooth and surjective onto $[0,\infty)$ if restricted there, and its fibres are two points for $y > 0$ and one point for $y = 0$. The fibre type jumps, so no local product structure holds at $0$: $p^{-1}((-1,1)) \cap p^{-1}([0,1))$ is a neighbourhood of $0$ that is not homeomorphic to a product of an interval with two points.
