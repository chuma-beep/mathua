# Right spherical triangles

A right spherical triangle has one angle of 90 degrees, so its parts satisfy relations that reduce to the plane ones for small triangles.

## Angles of a right spherical triangle

Write the right angle as \(C\) and the sides opposite the other two angles as \(a\) and \(b\),
with the hypotenuse \(c\). Angles are measured in degrees; sides are measured as angles at the
centre of the sphere. With \(a = 30\) and \(b = 40\) the triangle is fully determined. The plane
triangle with those legs would have \(A = 36.87\) degrees.

## The spherical Pythagorean relation

The relation is \(\cos c = \cos a\cos b\). With \(a = 30\) and \(b = 40\) it gives
\(\cos c = 0.86603(0.76604) \approx 0.66341\), so \(c \approx 48.44\) degrees. The plane
hypotenuse would be 50 degrees, so the spherical side is slightly short. The gap grows with the
size of the triangle and disappears as the triangle shrinks.

## Solving for an angle

Napier's rules give \(\tan A = \tan a/\sin b\). With \(a = 30\) and \(b = 40\),
\(\tan A = 0.57735/0.64279 \approx 0.89820\), so \(A \approx 41.93\) degrees. The check uses
\(\sin A = \sin a/\sin c\), which gives \(0.5/0.74825 \approx 0.66822\) and the same angle.

The two routes differ only in which pair of parts is used, so either can check the other. Every
right spherical triangle is fixed by any two of its five parts, so the other three are never free.

## Theorem (Right spherical triangles)

For a spherical triangle with $C = 90^\circ$, the ten Napier relations hold, in particular $\cos c = \cos a\cos b$, $\cos C = -\cos A\cos B$ with $C = 90^\circ$ forcing $\cos A\cos B = 0$, and $\tan a = \sin b\tan A$.

## Proof

Set $C = 90^\circ$ in the spherical law of cosines for sides to get the first relation. The law of cosines for angles, $\cos C = -\cos A\cos B + \sin A\sin B\cos c$, then gives the relation among the angles. The remaining Napier rules follow by applying the same laws to the complementary triangle and eliminating variables.

## Worked example

A right spherical triangle has $a = 30^\circ$ and $b = 45^\circ$. Find $A$.

**Step 1.** The side relation gives $\cos c = \cos 30^\circ\cos 45^\circ = 0.6124$, so $c \approx 52.24^\circ$.

**Step 2.** Use $\tan A = \tan a/\sin b = 0.5774/0.7071 = 0.8165$.

**Step 3.** $A = \arctan 0.8165 \approx 39.23^\circ$.

**Answer.** $A \approx 39.23^\circ$.

**Check.** The angle sum exceeds $180^\circ$ as spherical triangles require, and $A$ is less than $90^\circ$, consistent with the right angle at $C$ and the acute data.

### Counterexample

Napier's rules are often stated as a mnemonic with "complements" of the legs, and applying the mnemonic without the complement gives wrong angles. In the rule $\tan a = \sin b\tan A$, the quantity is the leg $a$ itself, while in the circular-part diagram its complement sits adjacent; a shifted application yields $\cot a$ instead. The mnemonic is a memory aid for the derived formulas, and the derivation must be kept in view.
