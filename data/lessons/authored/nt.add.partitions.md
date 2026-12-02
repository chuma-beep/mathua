# Partitions of an integer

A partition writes an integer as an unordered sum of positive integers. The partition function counts them and grows faster than any polynomial.

## The count

The partition function p of n counts unordered sums. Its values start one, one, two, three, five, seven, eleven and continue quickly.

## Distinct parts

Partitions into distinct parts are equinumerous with partitions into odd parts. Euler's identity is the generating function statement of that equality.

## The recurrence

Euler's pentagonal number theorem gives a recurrence for p of n. The recurrence uses only earlier values and generalised pentagonal numbers.

To check your understanding, list small partitions, count distinct partitions and name pentagonal numbers.

Partitions are unordered sums, and their generating function turns the count into a product over positive integers.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Hardy–Ramanujan asymptotic)

The partition number satisfies
$$p(n)\ \sim\ \frac{1}{4n\sqrt3}\,e^{\pi\sqrt{2n/3}}$$
as $n\to\infty$.

## Proof sketch

$p(n)$ is the coefficient of $x^n$ in $\prod_{k\ge1}(1-x^k)^{-1}$. Cauchy's integral formula turns that coefficient into a contour integral; the generating function has a modular transformation $x\mapsto e^{-2\pi i/z}$ derived from the Dedekind eta function, and deforming the contour to a circle near the unit disc makes the dominant contribution the pole at $x=1$. Evaluating the residue gives the stated exponential growth; Rademacher's exact formula sums over all roots of unity and yields the same leading term.

## Worked example

Estimate $p(100)$.

**Step 1.** Compute the exponent: $\pi\sqrt{200/3}=\pi\sqrt{66.667}=3.14159\cdot8.1650=25.651$.

**Step 2.** Exponentiate: $e^{25.651}\approx1.381\times10^{11}$.

**Step 3.** Divide by $4n\sqrt3=400\cdot1.73205=692.82$: $1.381\times10^{11}/692.82\approx1.993\times10^{8}$.

**Answer.** About $1.99\times10^{8}$, and the exact value is $p(100)=190{,}569{,}292$.

**Check.** The relative error is about $4.5\%$, which is what the next term in the asymptotic predicts at such a small $n$.

### Common mistake

Using the asymptotic at $n=10$ and expecting accuracy: $p(10)=42$ while the formula gives about $48$. The asymptotic is for large $n$ and the error is of relative size $e^{-c\sqrt n}$.
