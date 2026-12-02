# Spectral sequences

A spectral sequence is a bookkeeping device that converges to a graded object through successive pages of differentials.

## Pages

Each page has a differential whose square is zero, and the next page is the homology of the previous one.

## Bidegree

On an \(r\) by \(r\) grid the \(E_2\) page has \(r^2\) entries.

## Convergence

The sequence converges when the differentials eventually vanish on each entry.

To check your understanding, take homology, draw the grid and track an entry.

Spectral sequences compute a limit from a grid of approximations.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Convergence of a first-quadrant spectral sequence)

Let $E^{p,q}_r$ be a spectral sequence with differentials of bidegree $(r, 1-r)$, concentrated in the first quadrant. Then for each $(p,q)$ the entries stabilise for $r$ large, and the limit terms $E^{p,q}_\infty$ are the associated graded pieces of a filtration of a graded module $H^{p+q}$.

## Proof

First-quadrant concentration means that for fixed $(p,q)$ only finitely many differentials can have source or target $(p,q)$, since the bidegrees force the indices out of the quadrant. Hence each entry stabilises at some finite stage. The limit terms assemble into a filtered complex, and the associated graded of the filtration of the total cohomology is exactly the limit page, by the usual comparison of the two spectral sequences of the filtered complex.

## Worked example

Use the Leray spectral sequence to compute $H^*(S^1 \times S^1)$.

**Step 1.** The projection to the first factor gives $E_2^{p,q} = H^p(S^1, H^q(S^1))$.

**Step 2.** Both cohomologies are $\mathbb{Z}$ in degrees $0,1$, so $E_2$ has four nonzero entries.

**Step 3.** All differentials vanish, so $E_2 = E_\infty$.

**Answer.** The total cohomology has Betti numbers $1, 2, 1$, matching $H^*(T^2)$.

**Check.** The rank sum $1 + 2 + 1 = 4$ equals the dimension of $H^*(T^2)$ over $\mathbb{Q}$, and the Künneth formula gives the same answer.

### Counterexample

A spectral sequence can be degenerate and still not determine the total cohomology, because the extension problem remains. Two different filtered modules can have the same associated graded; for instance $\mathbb{Z}/4$ filtered by $0 \subseteq \mathbb{Z}/2 \subseteq \mathbb{Z}/4$ and $\mathbb{Z}/2 \oplus \mathbb{Z}/2$ have isomorphic associated gradeds but are not isomorphic. The spectral sequence converges to the graded pieces, and reconstructing the group needs an extension argument.
