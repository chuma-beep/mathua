# Counting poles

The number of poles inside a contour is read from the denominator's factors.

## Inside

Factor the denominator and count the roots that lie inside the contour, with multiplicity.

## Outside

Roots outside the contour do not contribute to the contour integral and are excluded from the count.

## Multiplicity

A repeated factor counts once per repetition, so the pole count is the degree inside the contour.

To check your understanding, factor the denominator, test the exterior and count repetitions.

Pole counting is root counting for the denominator.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (finiteness of poles in a compact set)

Let $f$ be analytic except at isolated singularities. Then any compact set $K$ meets only finitely many poles of $f$.

## Proof

Suppose $K$ met infinitely many poles $a_n$. Since $K$ is compact, some subsequence converges to $a \in K$. At a pole $a_n$ the function is unbounded in every neighbourhood, so $f$ cannot be analytic on any disc around $a$: every punctured neighbourhood of $a$ meets the pole set. That contradicts the assumption that the singularities are isolated.

## Worked example

Count the poles of $\tan z = \dfrac{\sin z}{\cos z}$ in $|z| < 4$, with orders.

**Step 1.** Poles occur where $\cos z = 0$, that is $z = \dfrac{\pi}{2} + k\pi$.

**Step 2.** List those with modulus below $4$: $\pm\dfrac{\pi}{2} \approx \pm 1.571$ qualify; $\pm\dfrac{3\pi}{2} \approx \pm 4.712$ do not.

**Step 3.** At each, $\sin z = \pm 1 \ne 0$ and $(\cos z)' = -\sin z \ne 0$, so both poles are simple.

**Answer.** Two simple poles, at $\pm\pi/2$.

**Check.** The residues are $1/(-\sin z)$ at each: at $\pi/2$ that is $-1$, at $-\pi/2$ it is $+1$, which is consistent with $\tan$ being odd.

### Common mistake

Including $3\pi/2$ because it is "in the same family". Its modulus $4.712$ exceeds $4$; the bound is the boundary of the question, not a suggestion.
