# Homotopy and Fundamental Group

**Homotopy:** A continuous deformation $H:X\times[0, 1]\to Y$ with $H(x, 0)=f(x)$ and $H(x, 1)=g(x)$. Loops up to homotopy form the fundamental group $\pi_1(X)$ under concatenation.

## Worked: winding number on the circle

Classify a loop $w$ on $S^1$ going twice around:

1. Lift $w$ to the universal cover $p:\mathbb{R}\to S^1$ starting at 0; the lift ends at 2.
2. A loop going once lifts to end at 1; going $n$ times ends at $n$.
3. Homotopic loops lift to the same endpoint, so the endpoint integer is the homotopy invariant.

So $\pi_1(S^1)$ is $\mathbb{Z}$: each loop carries an integer winding number, and homotopic loops share it.

## Worked: the sphere is simply connected

Contract a loop $w$ on $S^2$:

1. $w$ misses at least one point $p$ after a small perturbation (a loop is one-dimensional).
2. $S^2$ minus $p$ is homeomorphic to the plane, where the loop shrinks to a point.
3. Hence $w$ is null-homotopic in $S^2$.

So $\pi_1(S^2)$ is trivial: every loop contracts, unlike on the circle.

## Worked: maps into Euclidean space

Compare two maps $f, g:X\to\mathbb{R}^n$:

1. Set $H(x, t)=(1-t)f(x)+tg(x)$, the straight-line homotopy.
2. Each $H(x, t)$ stays in $\mathbb{R}^n$ since it is a vector space.
3. $H$ runs continuously from $f$ to $g$.

So any two maps into $\mathbb{R}^n$ are homotopic: Euclidean targets see no homotopy distinction.

## Theorem

**Theorem.** Homotopy of paths and of maps is an equivalence relation on the appropriate sets, and the fundamental group $\pi_1(X, x_0)$ is a group under concatenation of path classes, with identity the class of the constant path and inverse the class of the reversed path.

## Proof

Reflexivity uses the constant homotopy $H(s,t) = \gamma(s)$. Symmetry uses $H'(s,t) = H(s, 1-t)$. Transitivity uses the concatenation in time:

$$(H * H')(s,t) = \begin{cases} H(s, 2t) & t \le 1/2, \\ H'(s, 2t-1) & t \ge 1/2, \end{cases}$$

which is continuous by the pasting lemma because the two halves agree at $t = 1/2$.

For the group structure, let $[\gamma][\delta] = [\gamma \cdot \delta]$ where $(\gamma \cdot \delta)(t) = \gamma(2t)$ for $t \le 1/2$ and $\delta(2t-1)$ for $t \ge 1/2$. Associativity follows by comparing reparametrisations: both $(\gamma \cdot \delta) \cdot \epsilon$ and $\gamma \cdot (\delta \cdot \epsilon)$ traverse the same loops in the same order at different speeds, and a linear reparametrisation of $[0,1]$ gives a homotopy rel endpoints. The constant path $c_{x_0}$ satisfies $[c][\gamma] = [\gamma] = [\gamma][c]$ by a reparametrisation homotopy, and $[\bar\gamma][\gamma] = [c]$ by the standard shrinking homotopy $H(s,t) = \gamma(st)$ for $s \le 1/2$ and $H(s,t) = \gamma((1-s)t)$ for $s \ge 1/2$, which walks the loop out and back.

## Worked example

Take $X = S^1$, $\gamma(t) = e^{2\pi i t}$, and compute $[\gamma]^2 \cdot [\gamma]^{-1}$.

**Step 1.** $[\gamma]^2$ is the class of the loop $t \mapsto e^{4\pi i t}$, which winds twice.

**Step 2.** $[\gamma]^{-1}$ is the class of $t \mapsto e^{-2\pi i t}$, which winds once clockwise.

**Step 3.** Concatenation adds winding numbers, so the product has winding $2 - 1 = 1$.

**Answer.** $[\gamma]^2 \cdot [\gamma]^{-1} = [\gamma]$, and $\pi_1(S^1) \cong \mathbb{Z}$ with $[\gamma]$ a generator.

**Check.** The group law is abelian here, but the argument only used additivity of winding, which holds because $\mathbb{Z}$ is abelian; for $S^1 \vee S^1$ concatenation is genuinely non-abelian and $[\gamma]$ alone does not determine the class.

### Counterexample

Homotopy classes of loops do not form a group without a base point constraint. In $S^1$ consider the loop based at $1$ and the loop based at $-1$ given by $t \mapsto e^{2\pi i t + i\pi}$. Each is a representative of a class in $\pi_1$ at its own base point, but they cannot be concatenated: the second loop starts where the first ends only after a reparametrisation, and the class of the concatenation depends on a choice of path between the base points, which is a torsor over $\pi_1$ rather than a group element. The fundamental groupoid, not a group, is the invariant available without fixing $x_0$.
