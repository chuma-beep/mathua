# Dehn functions

The Dehn function measures the area needed to fill a loop of a given length. Linear Dehn function means the group is hyperbolic, and quadratic means the filling is Euclidean.

## The line

The Dehn function of \(\mathbb{Z}\) is linear, of exponent one. A loop on a line can be contracted without leaving its length.

## The plane

The Dehn function of \(\mathbb{Z}^2\) is quadratic, of exponent two. Filling a large square costs area proportional to the square of its side.

## Hyperbolic groups

Hyperbolic groups have linear Dehn functions. The thin-triangle condition bounds the filling area by a constant times the boundary length.

To check your understanding, read the exponent, read the exponent and read the exponent.

The Dehn function is the isoperimetric profile of a group.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (hyperbolic groups are exactly those with linear Dehn function).** Let $G = \langle S \mid R \rangle$ be a finite presentation and let $\operatorname{Area}(w)$ be the least number of relators (with conjugates) needed to write a word $w$ that represents the identity as a product in the free group. The Dehn function $\delta(n) = \max\{\operatorname{Area}(w) : \ell(w) \le n,\ w =_G e\}$ is, up to the usual equivalence of functions, an invariant of $G$. Then $G$ is hyperbolic if and only if $\delta(n) \le Cn$ for some constant $C$.

## Proof

One direction: in a $\delta$-hyperbolic Cayley $2$-complex, take a word $w$ of length $n$ representing the identity and a van Kampen diagram for it, a planar $2$-complex whose boundary is the closed curve $w$ and whose faces are relators. If the diagram has a "bulge", a vertex deep inside at distance more than $\delta$ from the boundary, the boundary curve would contain a geodesic triangle that is not $\delta$-thin, so every point of the diagram lies within $\delta$ of the boundary. Cutting along the boundary and using that the diagram is a disc, one shows by induction on the number of faces that the area is at most a constant times the length, since each face inside the $\delta$-band can be charged to a boundary segment; this gives $\delta(n) \le Cn$.

Converse: if $\delta(n) \le Cn$, then any loop of length $n$ bounds a disc made of at most $Cn$ relator tiles, so every point of the loop is joined to a fixed basepoint by a path that stays within $O(n)$ of the loop, and a thin-triangle condition follows with $\delta$ proportional to $C$. This is the standard equivalence; the essential content for computation is the linear bound.

## Worked example

Compute the Dehn function of $\mathbb{Z}^2 = \langle a, b \mid [a,b] \rangle$.

**Step 1.** Consider the word $w_n = a^n b^n a^{-n} b^{-n}$, the boundary of an $n \times n$ square in the grid, with $\ell(w_n) = 4n$.

**Step 2.** In a van Kampen diagram every face is a translate of the single relator, a unit square, and the diagram for $w_n$ is the $n \times n$ square tiled by $n^2$ unit squares.

**Step 3.** No diagram with fewer faces can have that boundary, because each face contributes at most one unit to the total horizontal displacement and the boundary needs $n^2$ of it.

**Step 4.** So $\operatorname{Area}(w_n) = n^2$ while $\ell(w_n) = 4n$, hence $\delta(n) \ge n^2/16$, and the tiling shows $\delta(n) \le n^2$.

**Answer.** $\delta_{\mathbb{Z}^2}(n) \asymp n^2$.

**Check.** For $n = 1$: $w_1 = aba^{-1}b^{-1}$ is the relator itself, area $1 = n^2$. For $n = 2$: the word has length $8$ and the diagram has $4$ faces.

### Counterexample

Linear Dehn function is not shared by all groups with quadratic growth; the two invariants are genuinely different. The Heisenberg group $\mathrm{Heis}(\mathbb{Z}) = \langle x,y,z \mid [x,y] = z,\ [x,z] = [y,z] = e \rangle$ has cubic growth of balls, yet its Dehn function is $n^2$, not $n^3$: the word $[x^n, y^n] = z^{n^2}$ has length about $4n$ and area $n^2$. So growth degree and Dehn function degree need not agree, and neither determines the other; a group with linear Dehn function is hyperbolic by the theorem regardless of its growth.
