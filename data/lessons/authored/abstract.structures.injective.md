# Injective modules

An injective module extends maps along injections. Over the integers, the rationals are injective and the integers are not.

## Definition

Every injection into an injective module extends a map out of it to any larger module.

## Examples

\(\mathbb{Q}\) is injective over \(\mathbb{Z}\), while \(\mathbb{Z}\) is not.

## Divisibility

Over a principal ideal domain, injective modules are exactly the divisible ones.

To check your understanding, draw the extension, test the rationals and divide by integers.

Injectivity is the dual of projectivity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Baer's criterion and injective modules)

A module $Q$ is injective if every injection $M \to N$ induces a surjection $\operatorname{Hom}(N,Q) \to \operatorname{Hom}(M,Q)$, equivalently every map from a submodule extends. By Baer's criterion it suffices to test extensions from ideals of $R$.

## Proof

If $Q$ is injective, the Hom sequence is exact and gives the surjectivity. Conversely, if every map from an ideal extends, take a map $f : I \to Q$ and consider the set of pairs $(J, g)$ with $I \subseteq J$ and $g$ extending $f$, ordered by extension; Zorn's lemma gives a maximal one, and if $J \ne R$ an element $a \notin J$ gives an ideal $J + (a)$ on which one extends by the hypothesis applied to $(J : a)$, contradicting maximality. Hence $J = R$.

## Worked example

Show that $\mathbb{Q}/\mathbb{Z}$ is injective over $\mathbb{Z}$.

**Step 1.** An ideal of $\mathbb{Z}$ is $(n)$, so Baer requires extending maps $(n) \to \mathbb{Q}/\mathbb{Z}$.

**Step 2.** A map sends $n$ to some element $x$; divisibility of $\mathbb{Q}/\mathbb{Z}$ gives $y$ with $ny = x$.

**Step 3.** So the map extends to all of $\mathbb{Z}$ by $1 \mapsto y$.

**Answer.** $\mathbb{Q}/\mathbb{Z}$ is an injective $\mathbb{Z}$-module.

**Check.** The extension uses divisibility, which is the module-theoretic content of injectivity over a PID.

### Counterexample

Injective does not imply projective, and the two notions separate over $\mathbb{Z}$. The module $\mathbb{Q}/\mathbb{Z}$ is injective but not projective: it is torsion, and a projective module over a PID is free, hence torsion-free unless zero. No splitting exists, and the duality between the two concepts is genuinely asymmetric.
