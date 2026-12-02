# Orthogonal projection

Orthogonal projection finds the point of a closed subspace closest to a given vector. In a Hilbert space the closest point is unique and the error is orthogonal to the subspace.

## Closest points

Take the subspace \(M\) spanned by \((1,1)\) in \(\mathbb{R}^2\) and the point \(x = (2,0)\). The closest point of \(M\) is \((1,1)\), and the distance is \(\sqrt{2} \approx 1.414\). Any other multiple of \((1,1)\) is farther away, so the nearest point is unique.

## The projection theorem

For a closed subspace \(M\) of a Hilbert space every \(x\) splits uniquely as \(Px + (x - Px)\), with \(Px\) in \(M\) and \(x - Px\) orthogonal to \(M\). Here \(x - Px = (1,-1)\), whose inner product with \((1,1)\) is 0. The map \(P\) is linear and has norm at most 1.

## Orthonormal expansions

With an orthonormal basis \(e_n\), the projection onto the span of the first \(N\) vectors is \(\sum_{n \le N} \langle x, e_n\rangle e_n\). For \(x = (2,0)\) and \(e_1 = (1,1)/\sqrt{2}\), the coefficient is \(\sqrt{2}\) and the projection is \((1,1)\). Best approximation and Fourier expansion are the same operation.

Projection replaces a vector by its shadow, and orthogonality is what makes the shadow the closest point.

## Theorem (Nearest point in a closed subspace)

Let $H$ be a Hilbert space and $M \subseteq H$ a closed linear subspace. For every $x \in H$ there is a unique $m \in M$ minimising $\|x - m\|$, and $x - m$ is orthogonal to $M$.

## Proof

Let $d = \inf_{m \in M}\|x - m\|$ and choose $m_n$ with $\|x - m_n\| \to d$. The parallelogram law applied to $x - m_n$ and $x - m_k$ gives $\|m_n - m_k\|^2 = 2\|x - m_n\|^2 + 2\|x - m_k\|^2 - 4\|x - (m_n+m_k)/2\|^2 \le 2\|x-m_n\|^2 + 2\|x-m_k\|^2 - 4d^2$, which tends to $0$, so $(m_n)$ is Cauchy; closedness puts its limit $m$ in $M$ and continuity gives $\|x - m\| = d$. Uniqueness follows from the same identity. If $\langle x - m, u\rangle = c \ne 0$ for some unit $u \in M$, then $m + \frac{c}{2}u$ is closer to $x$, since the squared distance drops by $|c|^2/4$.

## Worked example

Project $x = (1,2,3)$ onto $M = \{(t,t,0)\}$ in $\mathbb{R}^3$.

**Step 1.** Write the error $x - (t,t,0) = (1-t, 2-t, 3)$.

**Step 2.** Minimise $(1-t)^2 + (2-t)^2 + 9$: the derivative $-2(1-t) - 2(2-t) = 0$ gives $t = 3/2$.

**Step 3.** The projection is $m = (1.5, 1.5, 0)$ and the error is $(-0.5, 0.5, 3)$.

**Answer.** $m = (1.5, 1.5, 0)$, with $\|x - m\| = \sqrt{0.25 + 0.25 + 9} = \sqrt{9.5} \approx 3.082$.

**Check.** The error is orthogonal to the spanning vector $(1,1,0)$: $-0.5 + 0.5 = 0$, confirming the normal equations.

### Counterexample

Closedness is required. In $\ell^2$ let $M$ be the subspace of finitely supported sequences, which is not closed. Take $x = (1, 1/2, 1/3, \ldots)$, which lies in $\ell^2$. Every truncation $m_n$ gives $\|x - m_n\|$ decreasing to $0$, so $d = 0$, yet no finitely supported sequence equals $x$, and the infimum is not attained. The nearest point exists only because a closed subspace contains its limits.
