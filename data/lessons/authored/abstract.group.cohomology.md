# Group cohomology

Group cohomology computes derivations modulo inner derivations. It classifies extensions and fixed points across a resolution.

## Definition

\(H^1(G,A)\) is the quotient of crossed homomorphisms by principal ones, and \(H^0(G,A)\) is the fixed subgroup.

## Vanishing

For a cyclic group acting trivially on a module, the positive cohomology groups have order one in the simplest cases.

## Free groups

For a free group of rank \(r\), \(H^1\) with trivial integer coefficients has rank \(r\).

To check your understanding, take crossed maps, use the resolution and count generators.

Cohomology packages extension data into a sequence of abelian groups.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Group cohomology via the standard resolution)

For a group $G$ and a $G$-module $M$, the cohomology $H^n(G,M)$ is computed by the complex of $n$-cochains $C^n = \{\text{functions } G^n \to M\}$ with the differential $(d f)(g_1,\ldots,g_{n+1}) = g_1 f(g_2,\ldots) + \sum(-1)^i f(\ldots,g_ig_{i+1},\ldots) + (-1)^{n+1}f(g_1,\ldots,g_n)$. Then $H^0 = M^G$ and $H^1$ classifies derivations modulo inner ones.

## Proof

The differential satisfies $d^2 = 0$ by a telescoping cancellation, exactly as in simplicial homology, so the cohomology is defined. A $0$-cochain is an element $m$, and $dm(g) = gm - m$, so vanishing means $G$-invariance. A $1$-cochain is a function $f$, and the cocycle condition is the derivation identity $f(gh) = f(g) + g f(h)$; coboundaries are the inner derivations. So $H^1$ measures the failure of derivations to be inner.

## Worked example

Compute $H^1(G,M)$ for $G$ trivial.

**Step 1.** With trivial action, a derivation satisfies $f(gh) = f(g) + f(h)$, so $f$ is a homomorphism to the additive group of $M$.

**Step 2.** If $G$ is trivial, $f$ is determined by $f(e) = 0$, so the only derivation is zero.

**Step 3.** Hence $H^1 = 0$.

**Answer.** $H^1(1, M) = 0$, consistent with the general vanishing of positive cohomology for the trivial group.

**Check.** The complex computes the cohomology of a point, whose positive cohomology vanishes, and the computation agrees.

### Counterexample

Cohomology is not determined by the module's additive structure alone, and the action matters. With $M = \mathbb{Z}$ and $G = C_2$ acting by negation, $H^1$ is trivial; with the trivial action, $H^1 = \operatorname{Hom}(C_2,\mathbb{Z}) = 0$ as well, so this pair does not separate the actions. Take instead $M = \mathbb{Z}/2$ with trivial action: $H^1(C_2, \mathbb{Z}/2) = \operatorname{Hom}(C_2,\mathbb{Z}/2) \cong \mathbb{Z}/2$, while for a suitable nontrivial action the group can vanish, showing that the module alone is insufficient data.
