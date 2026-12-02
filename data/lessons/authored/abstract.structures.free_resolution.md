# Free resolutions

A free resolution presents a module as the homology of a complex of free modules. Its length measures homological dimension.

## Construction

Choose a free module surjecting onto the module, then repeat with the kernel until the kernel is free or zero.

## Betti numbers

The ranks of the free modules are the Betti numbers of the resolution.

## Length

A module of projective dimension n has a resolution of length n.

To check your understanding, cover the module, count the generators and count the maps.

Free resolutions replace a module by a chain of free ones.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Existence of free resolutions)

Every module $M$ over a ring $R$ has a free resolution: an exact sequence $\cdots \to F_2 \to F_1 \to F_0 \to M \to 0$ with each $F_i$ free. If $R$ is Noetherian and $M$ is finitely generated, the resolution can be chosen with finitely generated free modules.

## Proof

Choose a generating set of $M$ and a free module $F_0$ mapping onto $M$; the kernel $K_0$ is a submodule, and one repeats: choose generators of $K_0$, a free module $F_1$ onto it, and continue. Exactness is built in at each stage. If $R$ is Noetherian and $M$ finitely generated, the kernel of a surjection from a finitely generated free module is again finitely generated, so the construction stays finite at every stage.

## Worked example

Build a free resolution of $\mathbb{Z}/2$ over $\mathbb{Z}$.

**Step 1.** $F_0 = \mathbb{Z}$ maps onto $\mathbb{Z}/2$ by reduction.

**Step 2.** The kernel is $2\mathbb{Z} \cong \mathbb{Z}$, so $F_1 = \mathbb{Z}$ with multiplication by $2$.

**Step 3.** The map $F_1 \to F_0$ is injective, so the resolution terminates.

**Answer.** $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ is a free resolution.

**Check.** Exactness at the middle holds because the image of multiplication by $2$ is exactly the kernel of reduction mod $2$, and the other spots are exact by construction.

### Counterexample

Resolutions need not be finite even for finitely generated modules over non-regular rings, which is why homological dimension is informative. Over $R = k[x]/(x^2)$ the module $k$ has resolution $\cdots \to R \xrightarrow{x} R \xrightarrow{x} R \to k \to 0$, continuing indefinitely, so $k$ has infinite projective dimension. The ring is not regular, and finite resolutions exist exactly for modules of finite projective dimension.
