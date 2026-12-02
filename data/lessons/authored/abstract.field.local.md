# Local fields

A local field is complete with respect to a discrete valuation and has a finite residue field. Its extensions are described by ramification and residue degree.

## Definition

A local field carries a discrete valuation, is complete in that valuation and has a finite residue field.

## Ramification

The degree of an extension factors as the product of the ramification index and the residue degree.

## Residue field

The residue field is finite, with size a prime power.

To check your understanding, find the valuation, compute e and take the quotient.

Local fields package arithmetic into a valuation and a residue field.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Local fields and their residue fields)

A local field is a field complete with respect to a discrete valuation and with finite residue field, or a finite extension of $\mathbb{R}$, $\mathbb{C}$ or $\mathbb{Q}_p$. For a finite extension $L/K$ of local fields, $[L:K] = e f$ where $e$ is the ramification index and $f$ the residue degree.

## Proof

Let $v_K, v_L$ be the valuations, normalised. The value group of $L$ contains that of $K$ with finite index $e$, and the residue field extension has degree $f$. Counting the sizes of successive quotients $\mathfrak{p}_L^n/\mathfrak{p}_L^{n+1}$ over the residue field and comparing with $K$ gives the product formula; additivity of the degree over towers then follows because both $e$ and $f$ multiply.

## Worked example

Compute $e$ and $f$ for $\mathbb{Q}_p(\sqrt p)/\mathbb{Q}_p$ with $p$ odd.

**Step 1.** The minimal polynomial is $x^2 - p$, Eisenstein at $p$, so the extension is totally ramified: $e = 2$.

**Step 2.** The residue field is unchanged, so $f = 1$.

**Step 3.** The product $ef = 2$ equals the degree.

**Answer.** $e = 2$, $f = 1$, a totally ramified quadratic extension.

**Check.** The uniformiser $\sqrt p$ has valuation $1/2$ in the normalised extension valuation, so the value group is $\frac12\mathbb{Z}$, of index $2$ in $\mathbb{Z}$.

### Counterexample

Unramified extensions have $e = 1$, and the two extremes are genuinely different. For $\mathbb{Q}_p(\zeta_{p-1})/\mathbb{Q}_p$ the extension is unramified with $f = p-1$ and $e = 1$, since the roots of unity of order prime to $p$ lift from the residue field. Neither $e$ nor $f$ alone determines the extension, and the pair $(e,f)$ is the invariant that does.
