# The Law of Sines


## Definition

The law of sines states that in any triangle, the ratio between the length of a side and the sine of its opposite angle is the same for all three sides. For a triangle with sides \(a, b, c\) opposite to angles \(\alpha, \beta, \gamma\) respectively, this common ratio equals twice the radius \(r\) of the circumscribed circle:

\[
\frac{a}{\sin \alpha} = \frac{b}{\sin \beta} = \frac{c}{\sin \gamma} = 2r
\]

The quantity \(2r\) is the diameter of the circumcircle, that is, the unique circle passing through all three vertices of the triangle.

![Law of sines with circumcircle](/diagrams/algebrica/law-of-sines.svg)

The law of sines is particularly useful when some sides or angles of a triangle are known and the remaining ones must be determined, since each unknown can be recovered through a simple proportion.


To establish the equality of the three ratios, consider the altitude \(h\) drawn from the vertex opposite to side \(c\) to the side \(c\) itself. By the definition of the sine function applied to angles \(\alpha\) and \(\beta\), one has \(\sin(\alpha) = h/b\) and \(\sin(\beta) = h/a\), from which \(b\sin(\alpha) = h = a\sin(\beta)\). Dividing both sides by \(\sin(\alpha)\sin(\beta)\) yields:

\[
\frac{a}{\sin(\alpha)} = \frac{b}{\sin(\beta)}
\]

An identical argument applied to the altitude from the vertex opposite to side \(a\) gives \(\sin(\beta) = h'/c\) and \(\sin(\gamma) = h'/b\), and therefore:

\[
\frac{b}{\sin(\beta)} = \frac{c}{\sin(\gamma)}
\]

Since the first ratio equals the second and the second equals the third, all three are equal.

To see why the common value is \(2r\), note that when the triangle is inscribed in its circumcircle of radius \(r\), the inscribed angle theorem implies that the chord of length \(a\) subtends a central angle of \(2\alpha\). The relationship between a chord and the radius of the circle then gives \(a = 2r\sin(\alpha)\), from which \(a/\sin(\alpha) = 2r\). The same holds for the other two sides by symmetry.

> The law of sines is often used in conjunction with the law of cosines, which provides a complementary approach to solving triangles when different combinations of sides and angles are known.


## Example 1

Consider a triangle in which \(\alpha = 40^\circ\), \(\beta = 65^\circ\) and \(a = 10\). The goal is to determine the length of side \(b\), which lies opposite to \(\beta.\) Since the interior angles of any triangle sum to \(180^\circ\), the third angle is \(\gamma = 180^\circ - 40^\circ - 65^\circ = 75^\circ\). Applying the law of sines to the pair involving \(a\) and \(b\) gives:

\[
\frac{10}{\sin 40^\circ} = \frac{b}{\sin 65^\circ}
\]

Multiplying both sides by \(\sin 65^\circ\) isolates \(b\):

\[
b = \frac{10 \cdot \sin 65^\circ}{\sin 40^\circ} = \frac{10 \cdot 0.9063}{0.6428} \approx 14.1
\]

The length of side \(b\) is approximately 14.1 units.

## The ambiguous case

In the Side-Side-Angle (SSA) configuration, where two sides \(a\) and \(b\) and an angle \(\alpha\) opposite to one of them are given, the law of sines does not necessarily determine a unique triangle. Isolating \(\sin(\beta)\) from the proportion yields:

\[
\sin(\beta) = \frac{b \sin(\alpha)}{a}
\]

Since the sine function satisfies \(\sin(\theta) = \sin(180^\circ - \theta)\) for every \(\theta \in (0^\circ, 180^\circ)\), this value may correspond to two distinct angles, \(\beta\) and \(180^\circ - \beta\). Whether neither, one, or both of these yield a valid triangle depends on the relative magnitudes of \(a\), \(b\), and the altitude from the vertex opposite to \(c\). Each candidate value of \(\beta\) must therefore be examined individually to verify that the resulting angles sum to less than \(180^\circ\) and that all sides are positive.

## Example 2

Consider a triangle in which \(\alpha = 35^\circ\), \(a = 7\) and \(b = 10\). The goal is to determine all possible values of angle \(\beta\) and, for each, the corresponding triangle. Applying the law of sines to isolate \(\sin(\beta)\) gives:

\[
\begin{align}
\sin(\beta) &= \frac{b \sin(\alpha)}{a} \\\\[6pt]
&= \frac{10 \cdot \sin 35^\circ}{7} \\\\[6pt]
&= \frac{10 \cdot 0.5736}{7} \\\\[6pt]
&\approx 0.8194
\end{align}
\]

Since \(0 < 0.8194 < 1\), the equation \(\sin(\beta) = 0.8194\) admits two solutions in \((0^\circ, 180^\circ)\):

\[
\begin{align}
\beta_1 &= \arcsin(0.8194) \approx 55.0^\circ \\\\[6pt]
\beta_2 &= 180^\circ - 55.0^\circ = 125.0^\circ
\end{align}
\]

Each value must be checked against the constraint that all three angles sum to \(180^\circ\). For \(\beta_1 = 55.0^\circ\), the third angle is:
\[\gamma_1 = 180^\circ - 35^\circ - 55^\circ = 90^\circ\]

This angle is positive, so the first triangle is valid. For \(\beta_2 = 125.0^\circ\), the third angle is:
\[\gamma_2 = 180^\circ - 35^\circ - 125^\circ = 20^\circ\]

This case is also positive, so the second triangle is valid as well. The two triangles are non-congruent: the first has angles \(35^\circ, 55^\circ, 90^\circ\) and the second has angles \(35^\circ, 125^\circ, 20^\circ\).

Both are consistent with the given data \(\alpha = 35^\circ\), \(a = 7\), \(b = 10\), confirming that two distinct triangles can satisfy the same initial conditions.

## A geometric criterion for the ambiguous case

The algebraic analysis of the ambiguous case can be complemented by a geometric criterion that allows the number of valid triangles to be determined before performing any computation. Given the angle \(\alpha\) and the two sides \(a\) and \(b\), the quantity \(b \sin(\alpha)\) coincides with the altitude of the triangle measured from the vertex opposite to side \(c\). Comparing this altitude with the length of \(a\) is sufficient to predict how many triangles are compatible with the given data.

Four situations arise depending on the relative size of \(a\) with respect to \(b \sin(\alpha)\) and \(b\).

+ When \(a < b \sin(\alpha)\), the side \(a\) is too short to reach the base from the vertex of \(\alpha\), and no triangle exists.
+ When \(a = b \sin(\alpha)\), the side \(a\) coincides with the altitude itself, producing exactly one right triangle with the right angle at the vertex opposite to \(c\).
+ When \(b \sin(\alpha) < a < b\), the side \(a\) reaches the base in two distinct points, and two non-congruent triangles satisfy the given data.
+ When \(a \geq b\), only one of the two possible positions yields a geometrically consistent triangle, and the configuration is again uniquely determined.

> The expression \(b \sin(\alpha)\) should be read as the altitude from the vertex of angle \(\alpha\) to the line containing side \(c\). This interpretation makes the criterion easy to recall, since the question reduces to whether \(a\) falls short of this altitude, equals it, lies between it and \(b\), or exceeds \(b\).


The criterion is consistent with the second example discussed above. With \(\alpha = 35^\circ\) and \(b = 10\), the altitude is:

\[
b \sin(\alpha) = 10 \cdot \sin 35^\circ \approx 5.74
\]

Since \(a = 7\) satisfies \(5.74 < 7 < 10\), the configuration falls in the range where two triangles coexist, which is precisely the outcome obtained from the algebraic analysis.

## Theorem (Law of sines)

In a triangle with sides $a, b, c$ opposite angles $A, B, C$, $\frac{a}{\sin A} = \frac{b}{\sin B} = \frac{c}{\sin C} = 2R$, where $R$ is the circumradius.

## Proof

Drop the altitude from $C$ to side $c$, dividing the base into parts $h/\tan A$ and $h/\tan B$ with $h = b\sin A$. Computing the same altitude from the other side gives $h = a\sin B$, so $a\sin B = b\sin A$ and the first equality follows. The common ratio is the diameter, seen by inscribing the triangle in its circumcircle and using the inscribed-angle theorem: side $a$ subtends a chord whose length is $2R\sin A$.

## Worked example

Two angles of a triangle are $40^\circ$ and $60^\circ$, and the side opposite $40^\circ$ is $8$. Find the side opposite $60^\circ$.

**Step 1.** The ratio is $8/\sin 40^\circ \approx 12.446$.

**Step 2.** The required side is $12.446\sin 60^\circ \approx 10.778$.

**Step 3.** Its opposite angle is the larger one, so the side is longer than $8$, consistent.

**Answer.** The side is about $10.78$ units.

**Check.** The angles sum to $100^\circ$, leaving $80^\circ$ for the third, and the sides $8, 10.78$ and the third are in increasing order with the angles, as the law requires.

### Counterexample

The law of sines does not determine a triangle from two sides and a non-included angle, and the ambiguous case is real. Given $a = 10$, $b = 12$ and $A = 30^\circ$, the equation gives $\sin B = 12\sin 30^\circ/10 = 0.6$, with two possible angles $B \approx 36.87^\circ$ and $143.13^\circ$. Both may give valid triangles, so the data admit two solutions rather than one.
