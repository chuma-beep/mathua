# Genus of a Surface

**Genus:** For a closed orientable surface, the genus is the number of handles: the sphere has genus 0, the torus genus 1, the double torus genus 2, and so on. The Euler characteristic and the genus determine each other by $\chi = 2 - 2g$.

## Handles and holes

Adding a handle to a surface lowers its Euler characteristic by 2. The sphere has $\chi = 2$; attach one handle and the torus has $\chi = 0$; attach another and the double torus has $\chi = -2$. The genus counts handles, not the number of holes in the informal sense.

## Worked: reading genus from Euler characteristic

1. A surface with $\chi = 0$ solves $2 - 2g = 0$, so $g = 1$.
2. A surface with $\chi = -4$ solves $2 - 2g = -4$, so $g = 3$.
3. A surface with genus 4 has $\chi = 2 - 2(4) = -6$.

So one number, $\chi$, carries the same information as the genus for closed orientable surfaces.

## Orientable versus non-orientable

For a closed non-orientable surface the formula becomes $\chi = 2 - k$, where $k$ is the number of crosscaps. The projective plane has $\chi = 1$ and $k = 1$; the Klein bottle has $\chi = 0$ and $k = 2$. Orientability is therefore part of the classification, not a consequence of $\chi$: the torus and the Klein bottle share $\chi = 0$.

## Theorem

**Theorem.** Every closed connected orientable surface is homeomorphic to a sphere with $g$ handles for a unique $g \geq 0$, its genus, and its Euler characteristic is $\chi = 2 - 2g$. Every closed connected non-orientable surface is a sphere with $k$ crosscaps for a unique $k \geq 1$, with $\chi = 2 - k$.

## Proof

Triangulate the surface. Because it is a closed surface, it is a compact $2$-manifold and admits a finite triangulation; choose one with the fewest triangles. If some edge borders the same triangle on both sides, the surface is a sphere or a projective plane and the classification is immediate, so assume every edge has two distinct incident triangles.

If some vertex has link a cycle of length $3$, the star of that vertex is a disc bounded by a $3$-cycle, and removing that vertex and its incident triangles yields a smaller triangulation of the same surface, contradicting minimality. Hence every vertex link has length at least $4$.

Now split into cases. If there is an edge whose two incident triangles form a neighbourhood that is not a disc, the surface contains a Möbius band, and cutting along the boundary circle of that band and capping produces a surface with smaller $\chi$ and one crosscap removed; iterating leaves either a sphere or a sphere with crosscaps. If every edge neighbourhood is a disc, the surface is orientable and cutting along a non-separating simple closed curve and capping reduces the genus by one; iterating leaves the sphere. Each cut-and-cap changes $\chi$ by exactly $2$ in the orientable case and by $1$ in the non-orientable case, giving the stated formulae, and the sequences terminate because $\chi$ is bounded above by $2$.

## Worked example

Determine the genus of a surface triangulated with $V = 7$, $E = 21$, $F = 14$.

**Step 1.** $\chi = V - E + F = 7 - 21 + 14 = 0$.

**Step 2.** If the surface is orientable, $2 - 2g = 0$ gives $g = 1$.

**Step 3.** Check consistency: a genus-one surface, the torus, has a triangulation with $7$ vertices, $21$ edges and $14$ faces, the minimal one.

**Answer.** The surface is a torus, of genus $1$, provided it is orientable.

**Check.** The same counts are also consistent with $2 - k = 0$, which would say $k = 2$ crosscaps, namely the Klein bottle. The counts alone do not decide orientability, which is why the theorem's uniqueness is per orientability class.

### Counterexample

The Euler characteristic alone does not determine a surface, so genus cannot be read off without orientability. $\chi = 0$ is achieved by the torus and by the Klein bottle; $\chi = 1$ by the projective plane, and $\chi = 2$ by the sphere, but also by the closed non-orientable surface with $k = 0$ crosscaps, which does not exist. The classification needs both $\chi$ and the first Stiefel-Whitney class, and neither determines the other.
