# Cheeger's inequality

Cheeger's inequality relates the edge expansion of a graph to the second eigenvalue of its normalized Laplacian.

## Edge expansion

The Cheeger constant \(h(G)\) is the minimum of \(|\partial S|/|S|\) over sets \(S\) of at most half the vertices. It measures the cheapest way to cut off a small piece.

## The inequality

For the normalized Laplacian, \(\frac{1-\lambda_2}{2}\le h(G)\le\sqrt{2(1-\lambda_2)}\). A large spectral gap therefore forces good expansion, and good expansion forces a gap, up to a square root.

## Examples

The complete graph \(K_n\) has \(h=n/2\) and \(\lambda_2=n/(n-1)\), so the upper bound is far from tight. A long path has small \(h\) and small \(\lambda_2\), and the two sides of the inequality are of the same order.

To check your understanding, choose a small set, lower bound the gap and compute the complete graph case.

The spectral gap and the cheapest cut bound each other, with a square-root loss in one direction.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Cheeger inequalities)

Let $h(G)=\min_S |\partial S|/\min(|S|,n-|S|)$ be the conductance and $\lambda_2$ the second Laplacian eigenvalue. Then $h^2/2\le\lambda_2\le 2h$.

## Proof

For the upper bound take the indicator $x$ of a set $S$ with $x^{\mathsf T}Lx=|\partial S|$; centring it against $\mathbf 1$ and computing its Rayleigh quotient gives $\lambda_2\le2h$. For the lower bound, the Fiedler vector $x$ with $\lambda_2=x^{\mathsf T}Lx/\|x\|^2$ can be truncated at a suitable threshold to produce a set $S$ whose boundary satisfies $|\partial S|\ge \sqrt{\lambda_2/2}\min(|S|,n-|S|)$, using the coarea identity that expresses $\sum_{ij\sim}|x_i-x_j|$ as an integral over the level sets.

## Worked example

**Step 1.** For $C_n$, $h=2/n$ since a contiguous block of $n/2$ vertices has two boundary edges.
**Step 2.** $\lambda_2=2-2\cos(2\pi/n)\approx4\pi^2/n^2$.
**Step 3.** The bounds read $2/n^2\le4\pi^2/n^2\le4/n$, both true for $n\ge3$.

**Answer.** For $C_n$ the gap $\lambda_2$ is about $4\pi^2/n^2$ while $h$ is $2/n$.

**Check.** At $n=10$: $h=0.2$, $h^2/2=0.02$, $\lambda_2=2-2\cos(0.6283)=0.382$, $2h=0.4$, and indeed $0.02\le0.382\le0.4$.

### Common mistake

claiming equality in Cheeger; the two sides differ by a quadratic factor in the worst case.
