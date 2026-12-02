# Linear congruences

## Invertible coefficients

A congruence whose coefficient is coprime to the modulus can be solved by multiplying both sides by the coefficient's inverse. That inverse exists because of the coprimality, and it turns the congruence into one whose coefficient is one.

Finding the inverse is the extended Euclidean algorithm, and it is the only real work in the problem.

## When the coefficient is not a unit

A coefficient sharing a factor with the modulus may still be solvable, but the solutions are not unique: they form a set spaced by the modulus divided by the shared factor. The congruence has solutions exactly when the shared factor also divides the right-hand side.

Recognising that case matters, because there is no inverse to multiply by and the answer is a family rather than a residue.

## Least non-negative solutions

The solutions are residues, so the answer is usually given as the least one that is not negative. Two residues differing by the modulus are the same solution, and quoting the smallest keeps the answer canonical.

The check is a substitution: putting the answer back into the congruence must make the two sides congruent, and that verification is one multiplication.

## Theorem (when a linear congruence is solvable)

The congruence $ax\equiv b\pmod m$ has a solution exactly when $g=\gcd(a,m)$ divides $b$, and then it has exactly $g$ solutions modulo $m$, forming one residue class modulo $m/g$.

## Proof

The congruence says $m\mid ax-b$, so $ax-b=my$, that is $ax-my=b$. By Bézout the values of $ax-my$ are exactly the multiples of $g$, so a solution exists iff $g\mid b$. Dividing by $g$ gives $(a/g)x\equiv b/g\pmod{m/g}$ with $\gcd(a/g,m/g)=1$, so $x\equiv x_0\pmod{m/g}$ is unique, and lifting back to modulus $m$ produces the $g$ classes $x_0, x_0+m/g, \dots, x_0+(g-1)m/g$.

## Worked example

Solve $6x\equiv 9\pmod{15}$.

**Step 1.** $g=\gcd(6,15)=3$ and $3\mid 9$, so solutions exist.

**Step 2.** Divide the congruence and the modulus by $3$: $2x\equiv 3\pmod 5$.

**Step 3.** $2^{-1}\equiv 3\pmod 5$, so $x\equiv 9\equiv 4\pmod 5$.

**Step 4.** Lift to modulus $15$: $x\equiv 4,9,14$.

**Answer.** $x\equiv 4,9,14\pmod{15}$, exactly three solutions.

**Check.** $6\cdot 4=24\equiv 9$, $6\cdot 9=54\equiv 9$, $6\cdot 14=84\equiv 9\pmod{15}$.

### Common mistake

Dividing both sides by $g$ and forgetting to divide the modulus as well, which silently drops two of the three solutions.
