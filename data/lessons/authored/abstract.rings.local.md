# Local rings

A local ring has a unique maximal ideal. Localising at a prime produces one, and local information often determines global behaviour.

## Definition

A ring is local when it has exactly one maximal ideal, which then contains every non-unit.

## Localisation

Localising at a prime ideal \(\mathfrak{p}\) gives a local ring whose maximal ideal is the image of \(\mathfrak{p}\).

## Residue field

The quotient by the maximal ideal is a field, called the residue field.

To check your understanding, count maximal ideals, invert the complement and take the quotient.

Local rings isolate behaviour near a prime.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Characterisations of local rings)

A ring $R$ is local if it has a unique maximal ideal $\mathfrak{m}$. Equivalently, the set of nonunits of $R$ is an ideal, and equivalently $R/\mathfrak{m}$ is a field with $\mathfrak{m}$ the set of nonunits.

## Proof

If $R$ is local with maximal $\mathfrak{m}$, take $a$ not a unit. Then $(a) \ne R$, so $(a)$ lies in a maximal ideal, which must be $\mathfrak{m}$. Hence every nonunit lies in $\mathfrak{m}$, and units lie outside it, so the nonunits form the ideal $\mathfrak{m}$. Conversely if the nonunits form an ideal $I$, any proper ideal consists of nonunits, so it lies in $I$; hence $I$ contains every proper ideal and is the unique maximal one.

## Worked example

Show $\mathbb{Z}_{(p)}$ is local.

**Step 1.** Its elements are fractions with denominator coprime to $p$.

**Step 2.** A fraction is a unit exactly when its numerator is coprime to $p$.

**Step 3.** The nonunits are those with numerator divisible by $p$, forming the ideal $p\mathbb{Z}_{(p)}$.

**Answer.** $\mathbb{Z}_{(p)}$ is local with maximal ideal $p\mathbb{Z}_{(p)}$ and residue field $\mathbb{F}_p$.

**Check.** The quotient by the maximal ideal is $\mathbb{Z}_{(p)}/p\mathbb{Z}_{(p)} \cong \mathbb{F}_p$, a field, confirming the residue field computation.

### Counterexample

Finitely many maximal ideals do not make a ring local, and the distinction matters for Nakayama-type arguments. The ring $\mathbb{Z}/6\mathbb{Z}$ has exactly two maximal ideals, $(2)$ and $(3)$, so it is semilocal but not local. An element such as $2$ is neither a unit nor in a single maximal ideal, and the nonunits $\{0,2,3,4\}$ do not form an ideal since $2 + 3 = 5$ is a unit.
