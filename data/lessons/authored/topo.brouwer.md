# The Brouwer fixed point theorem

The Brouwer fixed point theorem says that a continuous map from a closed ball into itself must leave at least one point where it agrees with the identity. Every word in that sentence carries a hypothesis, and the standard informal versions drop at least one of them. This lesson states the theorem exactly, shows what fails when a hypothesis is removed and sketches the proof that a ball cannot retract onto its boundary.

## The theorem and its hypotheses

**Theorem (Brouwer).** Let \(n \ge 1\) and let \(D^n = \{x \in \mathbb{R}^n : \|x\| \le 1\}\) be the closed unit ball. Every continuous map \(f : D^n \to D^n\) has a fixed point, that is a point \(x\) with \(f(x) = x\).

The hypotheses are separate requirements, not adjectives of convenience.

- **Dimension.** The statement holds for every finite \(n\). It is not a statement about "a disk" in general, and it is not a statement about spheres: a nontrivial rotation of the circle \(S^1\) has no fixed point, and the sphere is not a ball. Dimension cannot be dropped either. On the Hilbert space \(\ell^2\), the closed unit ball is closed and bounded but not compact, and \(T(x) = \big(\sqrt{1-\|x\|^2}, x_1, x_2, \ldots\big)\) is a continuous self-map of it with no fixed point: a fixed point would force \(x = (c, c, \ldots)\) with \(c = \sqrt{1-\|x\|^2}\), and \(c = 0\) contradicts that equation while \(c > 0\) makes \(\|x\|\) infinite. The failure is again a failure of compactness, which is why the finite-dimensional hypothesis and the closed-and-bounded hypothesis are two faces of the same requirement.
- **Closed and bounded.** The domain is \(D^n\), the closure of the open ball. Both closedness and boundedness are used: an unbounded closed set such as \(\mathbb{R}\) admits \(f(x) = x+1\) with no fixed point, and the open interval \((0,1)\) admits \(f(x) = x/2\), whose only fixed point would be \(0\), which the set does not contain.
- **Self-map.** The codomain is the same ball. A continuous map from the ball into a larger space need not fix anything; for instance a translation of the plane restricted to the ball has no fixed point.
- **Continuity.** Without it the conclusion fails, as the example after this list shows.

**Example.** Without continuity the conclusion fails. On \(D^2\), define \(f(x) = -x\) for \(x \ne 0\) and \(f(0) = (1,0)\). The map sends the ball into itself, and no point is fixed: for \(x \ne 0\), \(-x = x\) forces \(x = 0\), and the image of \(0\) is not \(0\). The map is discontinuous at the origin, which is exactly where the fixed point would have to be.

The conclusion is existence of at least one fixed point. It does not claim uniqueness: the identity map fixes every point. It does not locate a fixed point, and it gives no algorithm that is guaranteed to find one quickly.

## The open disk and other failures

**Counterexample (the open disk).** Let \(U = \{x \in \mathbb{R}^2 : \|x\| < 1\}\) and define

\[
f(x) = \frac{x + (1,0)}{2}.
\]

The image lies in \(U\), because \(\|f(x)\| \le (\|x\| + 1)/2 < 1\). If \(x\) were fixed, then \(x = (x + (1,0))/2\), so \(x = (1,0)\), which has norm \(1\) and is not in \(U\). Hence \(f\) is a continuous self-map of the open disk with no fixed point. The failure is not a defect of the map: compactness of the closed ball is what the theorem needs, and the open ball is not compact.

The same map shows what the theorem is not saying. It is not true that "every continuous map of a disk into itself has a fixed point" without the adjective closed, and it is not true for an open ball of any dimension.

**Boundary points are fixed by a retraction if one existed.** The proof below rests on the claim that there is no continuous map \(r : D^n \to S^{n-1}\) with \(r(x) = x\) for \(x \in S^{n-1}\). Such a map is called a retraction, and it would be a continuous way to flatten the ball onto its boundary while pinning the boundary. The open-disk example above is exactly the same obstruction in a different form.

## Sketch of the proof

**Step 1: no fixed point gives a retraction.** Suppose \(f : D^n \to D^n\) is continuous and has no fixed point. For each \(x\), let \(r(x)\) be the point where the ray starting at \(f(x)\) and passing through \(x\) meets the sphere \(S^{n-1}\). Explicitly, \(r(x) = f(x) + t(x)\big(x - f(x)\big)\) where \(t(x) \ge 0\) is the larger root of \(\|r(x)\| = 1\), the far intersection of the ray with the sphere; solving the quadratic gives a continuous formula because \(x - f(x) \ne 0\), and the larger root is \(t(x)=1\) when \(x\) is on the sphere. For \(x\) on the sphere, \(r(x) = x\), so \(r\) is a retraction of the ball onto its boundary.

**Step 2: no retraction exists.** For \(n = 1\), a retraction of \([-1,1]\) onto \(\{-1,1\}\) would be continuous and surjective onto a disconnected set on a connected domain, which is impossible. For \(n = 2\), the fundamental group gives the argument: \(\pi_1(S^1) \cong \mathbb{Z}\) and \(\pi_1(D^2) = 0\). A retraction would make the inclusion \(S^1 \to D^2\) injective on fundamental groups, since \(r \circ i\) is the identity on \(S^1\), so \(\mathbb{Z}\) would inject into the trivial group. For general \(n\), the same argument uses homology: \(H_{n-1}(S^{n-1}) \cong \mathbb{Z}\) while \(H_{n-1}(D^n) = 0\), and a retraction would again force an injection from \(\mathbb{Z}\) into \(0\).

**Step 3: conclude.** Steps 1 and 2 contradict each other, so a continuous self-map of the closed ball must have a fixed point.

The proof shows where each hypothesis is spent. Continuity is used to build the retraction, compactness of the closed ball is what makes the ray hit the boundary, and the dimension appears in the homology of the sphere. A proof of the one-dimensional case can also be given by the intermediate value theorem applied to \(f(x) - x\), which is the same retraction argument written out for an interval.

A practical reading: the theorem is an existence result with strong hypotheses and no constructive content. It is used to prove that equations have solutions, not to compute them. When a problem asks for a fixed point of a specific map, the theorem guarantees one and a separate calculation finds it.
