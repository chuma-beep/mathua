# Associates and factorisation

Associates differ by multiplication by a unit, so every nonzero Gaussian integer has four associates, all with the same norm.

## The associate class

The associates of \(z\) are \(z,-z,iz,-iz\). They occupy four points of the square lattice at the same distance from the origin.

## Norm and associates

Multiplication by a unit does not change the norm, so all four associates share \(N(z)\).

## Choosing a representative

A factorisation is unique only after associates are identified, so a canonical representative is chosen by a rule such as positive real part.

To check your understanding, list the four associates, compare the norms and pick a canonical associate.

Associates are the Gaussian version of a sign, and factorisation is unique only up to them.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

List the associates of $2 + i$ and decide whether $2 + i$ and $2 - i$ are associates.

**Step 1.** Multiply by each unit: $(2+i)$, $i(2+i) = -1 + 2i$, $-(2+i) = -2 - i$, $-i(2+i) = 1 - 2i$.

**Step 2.** $2 - i$ is not in that list.

**Step 3.** Confirm by norm and by ratio: $(2-i)/(2+i) = \frac{(2-i)^2}{5} = \frac{3 - 4i}{5}$, not a Gaussian integer.

**Answer.** The associates are $2 + i$, $-1 + 2i$, $-2 - i$, $1 - 2i$; $2 - i$ is a distinct prime, the conjugate.

**Check.** All four associates have norm $5$, and $2-i$ also has norm $5$ yet differs: equal norm does not imply association.

## Derivation

Two elements are associates when one is a unit multiple of the other, which is exactly the equivalence relation "generate the same principal ideal". Since the units are $\{\pm1, \pm i\}$ and multiplication by $i$ is a quarter turn, each nonzero element has exactly four associates forming a square in the plane. In a unique factorisation domain, a factorisation is unique only up to ordering and up to replacing factors by associates, which is why the statement of unique factorisation must be phrased modulo units.
