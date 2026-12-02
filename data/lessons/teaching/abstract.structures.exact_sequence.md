# Exact Sequences

**Exact sequence:** A chain $\cdots \to A \to B \to C \to \cdots$ with image equals kernel at every step: everything arriving continues, nothing extra. Short exact $0 \to A \to B \to C \to 0$ says $A$ injects, $C$ is the cokernel, and $|B| = |A|\cdot|C|$ for finite groups.

## Worked: 0 → Z --2→ Z → Z/2 → 0

Verify exactness at each joint:
1. At the first $\mathbb Z$: kernel of $\times 2$ is 0, matching the image of $0 \to \mathbb Z$.
2. At the second $\mathbb Z$: image of $\times 2$ is $2\mathbb Z$; kernel of the projection is the evens $2\mathbb Z$. Match.
3. At $\mathbb Z/2$: the projection is onto, kernel of $\mathbb Z/2 \to 0$ is everything. Match.

So exactness is three local checks: kernels equal incoming images, joint by joint.

## Worked: orders multiply

For $0 \to A \to B \to C \to 0$ with $|A| = 2$, $|C| = 3$:
1. $A$ injects: 2 distinct elements land in $B$.
2. $C \cong B/\mathrm{im}(A)$: each coset has $|A| = 2$ elements, with $|C| = 3$ cosets.
3. So $|B| = 2 \cdot 3 = 6$: the middle order is forced by the ends.

So short exact sequences turn $B$ into $|A|$ copies of $C$, counting does the rest.

## Splitting

If the sequence splits, $B \cong A \oplus C$: the extension is trivial. Non-split extensions (like $Z_4$ over $0 \to Z_2 \to Z_4 \to Z_2 \to 0$) are where the theory bites.

## Theorem (Exactness and the snake lemma)

A sequence $\cdots \to M_{n+1} \xrightarrow{f} M_n \xrightarrow{g} M_{n-1} \to \cdots$ is exact at $M_n$ when $\ker g = \operatorname{im} f$. For a commutative diagram with exact rows, the snake lemma produces a connecting homomorphism $\ker \gamma \to \operatorname{coker}\alpha$ whose kernel and cokernel fit into a long exact sequence.

## Proof

The connecting map is defined by lifting $x \in \ker\gamma$ to $y$ in the middle row, pushing to $z$ in the second row, and taking its class modulo the image of the first row; exactness of the rows shows the class is independent of the lift. Exactness of the resulting six-term sequence is checked by diagram chasing at each spot, using that the rows are exact to produce preimages and that the maps commute to compare them.

## Worked example

Use exactness to identify a quotient.

**Step 1.** The sequence $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ is exact.

**Step 2.** Exactness at the middle says the image of multiplication by $2$ is the kernel of the reduction.

**Step 3.** Exactness at the right says the reduction is onto.

**Answer.** $\mathbb{Z}/2 \cong \mathbb{Z}/2\mathbb{Z}$, recovered from the exact sequence.

**Check.** Both maps have the right kernels and images, so exactness holds at all three spots, and the identification follows from the first isomorphism theorem.

### Counterexample

A sequence can be exact at every spot except one, and a single failure breaks the conclusions. The sequence $0 \to \mathbb{Z} \xrightarrow{4} \mathbb{Z} \xrightarrow{2} \mathbb{Z}/2 \to 0$ fails exactness in the middle, since the image of multiplication by $4$ is $4\mathbb{Z}$ while the kernel of reduction mod $2$ is $2\mathbb{Z}$; the cokernel of the first map has order $4$ but the kernel of the second has order $2$. Partial exactness is not enough for the isomorphism theorems.
