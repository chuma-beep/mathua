# Baby-step giant-step

Baby-step giant-step solves a discrete logarithm by trading memory for time. It meets in the middle at the square root of the group order.

## The split

Write the unknown exponent as i m plus j, where m is the ceiling of the square root of the order. The equation separates the two unknowns.

## The tables

The baby steps store small powers in a table. The giant steps multiply by the inverse of the generator raised to m and look for a match.

## The cost

Both the time and the memory are proportional to the square root of the order. That square root is the benchmark every discrete logarithm method is measured against.

To check your understanding, take the square root, build baby steps and count time.

Baby-step giant-step is a meet-in-the-middle search, and the square root in its name is the number of entries on each side.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (baby-step giant-step solves discrete log in $O(\sqrt N)$)

Let $g$ generate a group of order $N$ and $h=g^{x}$. With $m=\lceil\sqrt N\rceil$, write $x=im+j$ with $0\le j<m$. Then $h\,(g^{-m})^{i}=g^{j}$, so a table of the $m$ baby steps $g^{j}$ and at most $m$ giant steps find $x$ in $O(\sqrt N)$ time and memory.

## Proof

Every $x<N$ has a unique representation $im+j$ with $0\le i,j<m$ because $m^2\ge N$. Rearranging $g^{x}=h$ gives $h g^{-im}=g^{j}$, so the two lists intersect exactly at the correct pair, and a hash lookup of the baby steps makes each giant step constant time.

## Worked example

Solve $2^{x}\equiv 13\pmod{23}$.

**Step 1.** The group has order $22$, so $m=5$. Baby steps: $2^{0..4}\equiv 1,2,4,8,16$.

**Step 2.** $g^{-5}\equiv 32^{-1}\equiv 9^{-1}\equiv 18\pmod{23}$.

**Step 3.** Giant steps from $h=13$: $13$, then $13\cdot 18\equiv 4$. The value $4$ is the baby step $j=2$.

**Step 4.** $i=1$, $j=2$, so $x=1\cdot 5+2=7$.

**Answer.** $x=7$.

**Check.** $2^{7}=128=5\cdot 23+13\equiv 13\pmod{23}$.

### Common mistake

Forgetting to reduce $g^{-m}$ modulo the modulus before multiplying, which makes the giant steps grow without bound.
