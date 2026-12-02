# Monodromy

Monodromy measures how an analytic continuation changes when the path winds around a singularity.

## Follow a loop

Continue the function along a closed loop that avoids the singularities. The endpoint may lie on a different branch. The change is the monodromy of the loop.

## Compute the change of branch

For the logarithm, one counterclockwise loop adds 2 pi i. For a power z to the alpha, the change is a factor of e to the 2 pi i alpha. The winding number multiplies the change.

## Describe the monodromy

The monodromy group collects the changes from all loops. A trivial monodromy means the continuation is single-valued on the punctured domain. A nontrivial group signals a branch point.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Monodromy)

Let $f$ be analytic on a domain $D$ and let $\gamma_0, \gamma_1$ be paths in $D$ from $a$ to $b$ that are homotopic relative to endpoints. Then analytic continuation of a germ of $f$ along $\gamma_0$ and along $\gamma_1$ gives the same germ at $b$. Consequently, continuation around closed loops based at $a$ defines a homomorphism
$$\pi_1(D,a) \to \operatorname{Aut}(\text{germs at } a),$$
the monodromy representation, and if $D$ is simply connected the monodromy is trivial.

## Proof

Cover the homotopy $H(s,t)$ by finitely many discs on which the germ has a single-valued analytic continuation, using compactness of $[0,1]^2$ and the definition of analytic continuation as a local process. Order the discs so consecutive ones overlap, and continue the germ along a polygon through the centres; each step is single-valued on its disc, so the germ propagated along neighbouring $s$-values agrees on overlaps.

Agreement on overlaps propagates: the set of $s$ for which the continuation along $H(s,\cdot)$ equals the continuation along $H(0,\cdot)$ is open by local uniqueness and closed by continuity, hence all of $[0,1]$. So the endpoint germ is independent of the path within the homotopy class. Loops compose by concatenation, and continuation respects concatenation, so the map on $\pi_1$ is a homomorphism; a simply connected $D$ has trivial $\pi_1$, hence trivial monodromy.

## Worked example

**Step 1.** Take the logarithm germ $\log 1 = 0$ and continue it around the unit circle $\gamma(\theta) = e^{i\theta}$, $\theta \in [0,2\pi]$.

**Step 2.** On the simply connected cut plane $\mathbb{C}\setminus(-\infty,0]$ the principal branch is single-valued, so continuation along any arc of the circle avoiding the cut is forced: $F(\theta) = i\theta$.

**Step 3.** At $\theta = 2\pi$ the point returns to $1$, and the continued value is $2\pi i$, not $0$.

**Step 4.** Repeat: after $k$ turns the value is $2k\pi i$, so the monodromy homomorphism sends the generator $[\gamma]$ of $\pi_1(\mathbb{C}^\times) \cong \mathbb{Z}$ to translation by $2\pi i$.

**Answer.** The monodromy of $\log$ is $\mathbb{Z} \to \mathbb{C}$, $k \mapsto 2k\pi i$; on the universal cover the logarithm is the single-valued function $\theta \mapsto i\theta$ plus a constant.

**Check.** The monodromy is nontrivial exactly because $\mathbb{C}^\times$ is not simply connected: the loop around $0$ is not null-homotopic, and the value changed.

### Common mistake

Concluding that a function is single-valued because it has a local analytic continuation everywhere. Logarithms and roots continue locally at every point of $\mathbb{C}^\times$; what fails is the return value after a loop, which is a global property.
