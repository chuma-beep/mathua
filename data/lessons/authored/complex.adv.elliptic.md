# Elliptic functions

Elliptic functions are meromorphic and doubly periodic. They are the natural functions on a torus.

## Find the periods

A nonconstant elliptic function has two independent periods. The period lattice generates all periods. The quotient of the plane by the lattice is a torus.

## Locate the poles

In a fundamental parallelogram the function has at least two poles counted with multiplicity. The sum of the residues is zero. A single simple pole is impossible.

## Use the addition relation

The Weierstrass elliptic function satisfies a differential equation with a cubic right-hand side. Its addition formula combines two points on the associated cubic. The relation is the group law on the torus.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (a doubly periodic entire function is constant)

Let $f$ be meromorphic on $\mathbb{C}$ with two periods $\omega_1,\omega_2$ that are linearly independent over $\mathbb{R}$. If $f$ is entire then $f$ is constant.

## Proof

The period lattice $\Lambda=\mathbb{Z}\omega_1+\mathbb{Z}\omega_2$ tiles the plane by a fundamental parallelogram $P$. Continuity makes $f$ bounded on the closure of $P$, and every $z$ is $z_0+\lambda$ with $z_0\in P$ and $\lambda\in\Lambda$, so $|f(z)|=|f(z_0)|\le M$ on all of $\mathbb{C}$. Liouville's theorem then forces $f$ to be constant.

## Worked example

Consider the Weierstrass function with periods $\omega_1=2$ and $\omega_2=2i$,
$$ \wp(z)=\frac{1}{z^2}+\sum_{\lambda\ne0}\left(\frac{1}{(z-\lambda)^2}-\frac{1}{\lambda^2}\right). $$
Verify the period $2$.

**Step 1.** Replacing $z$ by $z+2$ reindexes the lattice sum: $\lambda$ runs over $\Lambda$ and so does $\lambda-2$.

**Step 2.** The subtracted term $1/\lambda^2$ depends only on the lattice, so the difference $\wp(z+2)-\wp(z)$ is zero whenever the series is differentiated term by term, since $\wp'$ is manifestly $2$-periodic.

**Step 3.** A function with zero derivative on the connected set $\mathbb{C}\setminus\Lambda$ is constant there, and evaluating at $z$ and $z+2$ with the same residues shows the constant is $0$.

**Answer.** $\wp$ has the two independent periods $2$ and $2i$ and is not constant, because it has a pole of order $2$ at each lattice point.

**Check.** At $z=1$ and $z=1+2i$ the series are identical after the shift by $2i$, so $\wp(1)=\wp(1+2i)$; and $\wp$ is unbounded near $0$, so it cannot be the constant allowed by the theorem — it is meromorphic, not entire, which is exactly why the theorem does not apply.

### Common mistake

The theorem forbids non-constant *entire* doubly periodic functions, not meromorphic ones. Claiming that no doubly periodic function exists ignores $\wp$ and the elliptic functions built from it; the correct statement is that a non-constant elliptic function must have poles, and the sum of the residues in a fundamental parallelogram is zero, so it cannot have a single simple pole.
