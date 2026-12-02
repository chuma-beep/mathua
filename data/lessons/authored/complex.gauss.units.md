# Units of the Gaussian integers

A unit is a Gaussian integer whose inverse is also a Gaussian integer. There are exactly four: 1, -1, i and -i.

## The four units

A unit must have norm one, and the only integer solutions of \(a^{2}+b^{2}=1\) are \((\pm1,0)\) and \((0,\pm1)\).

## Multiplication by a unit

Multiplying by \(i\) rotates a Gaussian integer by a quarter turn. Multiplication by \(-1\) negates both parts.

## Associates

Two Gaussian integers are associates when they differ by a unit. Every nonzero element has four associates, all with the same norm.

To check your understanding, count the units, apply a quarter turn and identify an associate.

Units are the only Gaussian integers with an inverse, and there are four of them.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Find every unit of $\mathbb{Z}[i]$ and factor $5$ in $\mathbb{Z}[i]$.

**Step 1.** A unit satisfies $z \mid 1$, hence $N(z) \mid 1$, so $N(z) = 1$.

**Step 2.** $a^2 + b^2 = 1$ has the four solutions $(\pm1, 0)$, $(0, \pm1)$, giving $1, -1, i, -i$.

**Step 3.** $5 = (2 + i)(2 - i)$ and $N(2 \pm i) = 5$, so neither factor is a unit.

**Answer.** Units $\{\pm1, \pm i\}$; $5 = (2+i)(2-i)$, a product of two conjugate primes.

**Check.** $(2+i)(2-i) = 4 + 1 = 5$, and neither factor has norm $1$, so the factorisation is genuine rather than trivial.

## Theorem (Units and unique factorisation)

The units of $\mathbb{Z}[i]$ are exactly $\{\pm 1, \pm i\}$, and $\mathbb{Z}[i]$ is a unique factorisation domain.

## Derivation

Units are the elements of norm $1$ by the argument above. For unique factorisation, $\mathbb{Z}[i]$ admits a Euclidean function $N$: given $z, w \ne 0$, write $z/w = \alpha + \beta i$ with $\alpha, \beta \in \mathbb{Q}$, choose integers $m, n$ with $|\alpha - m| \le 1/2$ and $|\beta - n| \le 1/2$, and set $q = m + ni$, $r = z - qw$. Then $N(r/w) = (\alpha - m)^2 + (\beta - n)^2 \le 1/2 < 1$, so $N(r) < N(w)$. A Euclidean domain is a principal ideal domain, and a principal ideal domain is a unique factorisation domain.
