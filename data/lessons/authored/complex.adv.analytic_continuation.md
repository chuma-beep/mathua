# Analytic continuation

Analytic continuation extends a power series beyond its original disk along paths that avoid singularities.

## Continue a power series

Re-expand the function around a new centre inside the old disk. The new series has its own radius. Repeating the process follows a path through the domain.

## Find the new radius

The radius is the distance from the new centre to the nearest singularity. The singularity may be a pole, a branch point or a natural boundary. The radius is not changed by the old series once the new centre is chosen.

## Identify the obstruction

A singularity blocks continuation along some paths. A branch point may allow continuation around it but not through it. A natural boundary blocks every path.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (uniqueness of analytic continuation)

Let $U$ be a connected open set and let $f,g$ be analytic on $U$. If $f=g$ on a set with an accumulation point inside $U$, then $f=g$ on all of $U$.

## Proof

Let $S=\{z\in U: f(z)=g(z)\}$. Continuity makes $S$ closed in $U$. If $z_0\in S$ is an accumulation point, expand $f-g$ in a power series about $z_0$; it vanishes on a set accumulating at the centre, so every Taylor coefficient is zero, hence $f=g$ on a disc around $z_0$. That disc lies in $S$, so $S$ is also open. A non-empty subset of a connected set that is both open and closed is the whole set.

## Worked example

The geometric series $f(z)=\sum_{n\ge0}z^n$ converges to $1/(1-z)$ for $|z|<1$.

**Step 1.** On the disc $|z|<1$ the function $1/(1-z)$ is analytic and agrees with the series, since $(1-z)\sum_{n=0}^{N}z^n=1-z^{N+1}$ and $z^{N+1}\to0$.

**Step 2.** The formula $1/(1-z)$ is analytic on $\mathbb{C}\setminus\{1\}$, which is connected and contains the unit disc.

**Step 3.** By the theorem the continuation is unique: any analytic $g$ on $\mathbb{C}\setminus\{1\}$ agreeing with the series on the disc equals $1/(1-z)$ everywhere.

**Answer.** $f$ extends to $1/(1-z)$ on $\mathbb{C}\setminus\{1\}$, and no other analytic extension exists.

**Check.** At $z=2i$ the extended value is $1/(1-2i)=(1+2i)/5$, while the original series diverges there because $|2i|=2>1$; the extension supplies a value the series cannot.

### Common mistake

Uniqueness needs a connected domain and an accumulation point inside it. On the disconnected set $\{|z|<1\}\cup\{|z-5|<1\}$ the zero function and the function that is $0$ on the first disc and $z-5$ on the second are both analytic and agree on the first disc but differ elsewhere, so no uniqueness holds.
