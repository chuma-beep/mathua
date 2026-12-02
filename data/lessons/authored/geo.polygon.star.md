# Star polygons

A star polygon connects every \(k\)-th vertex of a regular \(n\)-gon. When \(k\) and \(n\) share a factor, the figure splits into several cycles.

## The step

The notation \(\{n/k\}\) records \(n\) vertices joined in steps of \(k\). The step is taken modulo \(n\).

## The cycles

The number of separate cycles is the greatest common divisor of \(n\) and \(k\).

## The turning angle

Each edge turns by \(2\pi k/n\), so a single closed cycle needs \(n/\gcd(n,k)\) edges.

To check your understanding, read the notation, take the gcd and compute the turn.

A star polygon is determined by its vertex count and its step.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Star polygons)

A regular star polygon {n/k} connects every k-th vertex of a regular n-gon, and it closes exactly when n and k are coprime.

## Derivation

Stepping by k around n vertices returns to the start after n/gcd(n,k) steps. The path closes after n steps only when gcd(n,k) = 1, otherwise it traces a smaller star or polygon.

## Worked example

Does {6/2} form a star polygon? **Step 1.** gcd(6,2) = 2. **Step 2.** The step returns to the start after 3 vertices. **Step 3.** It traces two triangles. **Answer.** No, it is a compound of two triangles. **Check.** {5/2} closes, since gcd(5,2) = 1, and gives the pentagram.
