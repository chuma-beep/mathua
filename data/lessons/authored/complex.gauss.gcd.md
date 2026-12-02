# The Gaussian gcd

The Gaussian gcd is produced by the Euclidean algorithm and is unique up to multiplication by a unit.

## Euclidean steps

Each step replaces \(z,w\) by \(w,r\) with \(r=z-qw\). The final nonzero remainder is a gcd.

## Common divisors

A common divisor of \(z\) and \(w\) divides every integer combination, so it divides the gcd produced by the algorithm.

## Coprime pairs

Two Gaussian integers are coprime when their gcd is a unit. Conjugate pairs with coprime coordinates are an example.

To check your understanding, run one Euclidean step, test a common divisor and test for a unit gcd.

Uniqueness up to a unit is the Gaussian form of uniqueness of the gcd.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Compute $\gcd(11 + 7i,\, 4 + i)$ in $\mathbb{Z}[i]$ by the Euclidean algorithm.

**Step 1.** $\frac{11 + 7i}{4 + i} = \frac{(11 + 7i)(4 - i)}{17} = \frac{51 + 17i}{17} = 3 + i$, exactly.

**Step 2.** The remainder is $0$, so the last nonzero divisor $4 + i$ is a gcd.

**Step 3.** Check divisibility: $(4+i)(3+i) = 12 + 4i + 3i + i^2 = 11 + 7i$.

**Answer.** $\gcd = 4 + i$, up to multiplication by a unit.

**Check.** $N(4+i) = 17$ divides both $N(11+7i) = 170$ and $N(4+i)=17$, and the quotient $3+i$ is a Gaussian integer.

## Theorem (Gcd exists and is a unit multiple of a Bézout combination)

For $z, w \in \mathbb{Z}[i]$ not both zero, the Euclidean algorithm terminates with a greatest common divisor $d$, and there exist $s, t \in \mathbb{Z}[i]$ with $sz + tw = d$.

## Derivation

Each step replaces $(z, w)$ by $(w, r)$ with $N(r) < N(w)$, and a strictly decreasing sequence of nonnegative integers is finite, so the algorithm stops at a zero remainder. The last nonzero remainder divides every earlier remainder by back-substitution, hence divides $z$ and $w$; conversely any common divisor of $z$ and $w$ divides every remainder, so it divides $d$. Tracking the quotients through the same back-substitution produces $s$ and $t$. The gcd is unique only up to a unit, since multiplying by $i$ preserves divisibility.
