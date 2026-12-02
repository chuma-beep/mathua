# Semicontinuity

Semicontinuity relaxes continuity to one side. An upper semicontinuous function can jump down but not up.

## Upper and lower

A function is upper semicontinuous at \(x\) when \(\limsup_{y \to x} f(y) \le f(x)\). The indicator of \(\{0\}\) is upper semicontinuous, since it equals 1 at the origin and 0 elsewhere. Lower semicontinuity reverses the inequality. The indicator of an open set is lower semicontinuous, because its set of ones is open.

## Extreme values

An upper semicontinuous function on a compact set attains its maximum. The function \(-t^2\) on \([-1,1]\) is upper semicontinuous and peaks at 0 with value 0. It need not attain a minimum, which is why the two one-sided notions are not the same.

## Level sets

The superlevel set \(\{x : f(x) \ge a\}\) is closed when \(f\) is upper semicontinuous. For \(f(t) = -t^2\) and \(a = -1\) the set is \([-1,1]\), closed as promised. For a lower semicontinuous \(f\) the sublevel sets \(\{f \le a\}\) are closed instead, and the two families of closed sets determine the function.

Semicontinuity keeps the half of continuity that extremal arguments need, and the level sets record it.

## Theorem (Upper semicontinuity via open level sets)

A function $f : X \to \mathbb{R}$ is upper semicontinuous if and only if $\{x : f(x) < \alpha\}$ is open for every real $\alpha$.

## Proof

Suppose $f$ is upper semicontinuous at every point, meaning $\limsup_{y \to x} f(y) \le f(x)$, and take $x$ with $f(x) < \alpha$. Choose $\varepsilon = \alpha - f(x) > 0$; upper semicontinuity gives a neighbourhood $U$ of $x$ with $f(y) < f(x) + \varepsilon = \alpha$ for $y \in U$. So the level set is open. Conversely, if all the sets $\{f < \alpha\}$ are open and $f(x) < \alpha$, that set is a neighbourhood of $x$ on which $f < \alpha$, which is precisely the upper semicontinuity inequality.

## Worked example

Check that the indicator of a closed set is upper semicontinuous.

**Step 1.** Let $F \subseteq \mathbb{R}$ be closed and $f = 1$ on $F$, $0$ off $F$.

**Step 2.** For $\alpha \le 0$ the set $\{f < \alpha\}$ is empty; for $0 < \alpha \le 1$ it is $\mathbb{R} \setminus F$; for $\alpha > 1$ it is $\mathbb{R}$.

**Step 3.** All three are open because $F$ is closed.

**Answer.** $f$ is upper semicontinuous, though not continuous unless $F$ is also open.

**Check.** At a boundary point of $F$ the value is $1$ and nearby values off $F$ are $0$, so the limsup is at most $1 = f$, as upper semicontinuity requires.

### Counterexample

Upper semicontinuity is not continuity. The indicator of $[0,1]$ is upper semicontinuous and discontinuous at both endpoints, since values jump down as one leaves the set. The one-sided inequality permits downward jumps, and only a matching lower semicontinuity would rule them out.
