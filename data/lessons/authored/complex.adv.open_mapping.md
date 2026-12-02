# The open mapping theorem

A nonconstant analytic function maps open sets to open sets. This rules out a nonconstant analytic function that collapses an open set to a point.

## Identify an open image

The image of an open disk under a nonconstant analytic map is open. A constant map has a one-point image, which is not open. The theorem is local and does not require a global inverse.

## Test the hypothesis

The function must be analytic on the open set and not constant there. A zero derivative at one point does not make the function constant. The theorem still applies near that point.

## Apply the theorem

Openness implies that a nonconstant analytic function cannot have a local maximum of its modulus. It also implies that zeros are isolated. The theorem is the source of many maximum-principle arguments.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Open mapping)

If $f$ is analytic and non-constant on a domain $D$, then $f$ maps every open subset of $D$ to an open set.

## Proof

Let $z_0 \in D$ and let $w_0 = f(z_0)$. Because the zeros of $f(z) - w_0$ are isolated, there is $\rho > 0$ with $f(z) \ne w_0$ on $0 < |z - z_0| \le \rho$, and a smallest multiplicity $k \ge 1$ and analytic $h$ with $h(z_0) \ne 0$ such that
$$f(z) - f(z_0) = (z - z_0)^k h(z).$$
Choose $\delta > 0$ so that $|h(z) - h(z_0)| < |h(z_0)|/2$ on $|z - z_0| \le \delta$; then $|h|$ is bounded below there by $|h(z_0)|/2$ and above by $2|h(z_0)|$.

For small $w$ the equation $f(z) = w_0 + w$ becomes $(z-z_0)^k = w/h(z)$, which has $k$ distinct roots near $z_0$ by the argument principle applied on the small circle: the count of solutions of $f(z) = w_0 + w$ inside $|z-z_0| = \delta$ is the winding number of $f - w_0 - w$ around $0$, which is $k$ for every sufficiently small $w$. Hence every $w$ near $0$ is attained, so $f(z_0)$ is an interior point of $f(D)$, and $f(D)$ is open.

## Worked example

**Step 1.** Take $f(z) = z^2$ and the open disc $U = \{|z| < 1\}$. The image claim is $f(U) = \{|w| < 1\}$.

**Step 2.** If $|z| < 1$ then $|z^2| = |z|^2 < 1$, so $f(U) \subseteq \{|w|<1\}$.

**Step 3.** If $|w| < 1$ then $\sqrt{w}$ has modulus $\sqrt{|w|} < 1$, so $w = (\sqrt w)^2 \in f(U)$ with a preimage in $U$. Hence $f(U)$ is exactly the open disc.

**Step 4.** Contrast $g(z) = \operatorname{Re} z$ on the same disc. Its image is $(-1,1)$, which is open but is a set in $\mathbb{R}$, and as a map into $\mathbb{C}$ the image is the segment $(-1,1) + 0i$, which contains no disc. The map is not analytic.

**Answer.** $z^2$ maps the unit disc onto the unit disc, an open set; the real-part map is not analytic and its image has empty interior in $\mathbb{C}$.

**Check.** Openness is a local statement: near $z=0$ the map $z^2$ is $2$-to-$1$ but still sends small discs onto small discs, because the two branches cover the image disc twice.

### Common mistake

Assuming analytic maps send boundaries to boundaries of images. $z^2$ sends the unit circle onto the unit circle here, but $f(z) = z + 1/z$ on an annulus folds boundary arcs into the interior of the image.
