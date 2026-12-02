# Continuity in Metric Spaces

**Continuity:** a map between metric spaces is continuous when it preserves the way points approach each other, equivalently when the preimage of every open set is open.

## The epsilon-delta and open-set forms

A map between metric spaces is continuous at a point when, for every positive epsilon, there is a positive delta such that any point within delta of the given point is mapped within epsilon of the image. Continuity on the whole space means continuity at every point. The same condition is equivalent to the preimage of every open set being open, which is the form that carries over to general topological spaces and that makes continuity a purely topological notion, independent of the particular distance functions chosen.

## Equivalences and composition

A map is continuous exactly when it carries convergent sequences to convergent sequences with the expected limits, and exactly when the preimage of every closed set is closed. Compositions of continuous maps are continuous, and the identity is continuous, so continuity behaves as a structure-preserving notion. Uniform continuity, which fixes one delta for the whole space, is stronger; continuity plus compactness of the domain gives it, which is the Heine-Cantor theorem in metric form.

## Homeomorphisms

A continuous bijection whose inverse is also continuous is a homeomorphism, and it identifies the two spaces as topologically the same: every property defined from open sets, such as compactness and connectedness, is preserved in both directions. Continuity alone, without continuity of the inverse, does not suffice, because a continuous bijection can still collapse a discrete structure. Homeomorphism is the correct notion of sameness for metric spaces when the distances themselves are not part of the question.

## Theorem (Continuity via open preimages)

Let $f : X \to Y$ be a map of metric spaces. Then $f$ is continuous at every point if and only if $f^{-1}(V)$ is open in $X$ for every open $V \subseteq Y$.

## Proof

Suppose $f$ is continuous and $V$ open. Take $x \in f^{-1}(V)$ and let $y = f(x) \in V$. Choose $\varepsilon$ with $B(y,\varepsilon) \subseteq V$; continuity gives $\delta$ with $f(B(x,\delta)) \subseteq B(y,\varepsilon) \subseteq V$, so $B(x,\delta) \subseteq f^{-1}(V)$. Conversely assume preimages of open sets are open and fix $x$ and $\varepsilon$. The ball $B(f(x),\varepsilon)$ is open, so its preimage is open and contains $x$; some $B(x,\delta)$ lies inside it, which says $d(x,x') < \delta$ implies $d(f(x), f(x')) < \varepsilon$.

## Worked example

Check that $f(x) = 3x + 1$ is continuous by the preimage criterion on an interval.

**Step 1.** Take $V = (a,b)$ open.

**Step 2.** $f^{-1}(V) = \left(\frac{a-1}{3}, \frac{b-1}{3}\right)$, since $f$ is increasing and onto.

**Step 3.** That preimage is an open interval, hence open.

**Answer.** The preimage of every open interval is open, so $f$ is continuous.

**Check.** The epsilon-delta reading agrees: given $\varepsilon$ take $\delta = \varepsilon/3$, then $|3x + 1 - (3x_0 + 1)| = 3|x - x_0| < \varepsilon$.

### Counterexample

Pointwise continuity does not make preimages of open sets open for a map of the *whole* space in one direction only; the criterion fails when continuity is not assumed everywhere at once. Consider the step function $f = 0$ on $(-\infty, 0)$ and $f = 1$ on $[0, \infty)$, and the open set $(0.5, 1.5)$. Its preimage is $[0, \infty)$, which is not open, and $f$ is indeed discontinuous at $0$, so the theorem correctly detects the failure rather than merely permitting it.
