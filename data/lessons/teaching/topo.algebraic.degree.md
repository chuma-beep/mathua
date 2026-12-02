# Degree of a map

## Winding and Degree

The degree of a map from the circle to itself counts how many times the target is wrapped, with sign. The map sending z to z to the k is the model: its degree is k. The constant map has degree zero.

For maps between spheres of the same dimension, degree is defined by the induced map on top homology. It is an integer, and it is a homotopy invariant. Two maps of the circle are homotopic exactly when they have the same degree.

Degree can also be computed by counting preimages of a regular value with signs. That formula is the bridge between the homological definition and the differential-topology definition used in degree theory.

## Properties of Degree

Degree is multiplicative under composition. The degree of a composite is the product of the degrees. It is additive under connected sums in the appropriate sense, and it changes sign when the orientation of the target is reversed.

The antipodal map on the n-sphere has degree minus one to the power n plus one. On the circle it has degree one, on the two-sphere it has degree minus one, and the sign alternates with dimension.

Degree detects surjectivity for maps of spheres. A map of nonzero degree is surjective, because a missing point would allow the map to factor through a contractible space and have degree zero.

## Computing Examples

For the map z to z to the k on the circle, degree is k. For the map z to the conjugate of z to the k, degree is minus k. For a rotation, degree is one, and for a reflection, degree is minus one.

Products of maps have degree equal to the product of the degrees. The suspension of a map of the circle has the same degree on the suspended sphere. These operations let one build examples in every dimension.

Degree is stable under homotopy, so a numerical computation can be done on any convenient representative. This is why degree is useful in fixed point theory and in the study of vector fields on manifolds.

## Theorem

**Theorem (degree is a homotopy invariant).** Let \(f : S^1 \to S^1\) be continuous. The induced map \(f_* : H_1(S^1) \to H_1(S^1)\) is multiplication by an integer \(\deg f\), called the degree of \(f\). If \(f \simeq g\) then \(\deg f = \deg g\), and \(\deg(g \circ f) = \deg g \cdot \deg f\).

The integer can also be read off geometrically: pick a point \(y\) whose preimage is finite and at which \(f\) is a local homeomorphism, and sum \(+1\) over preimages where \(f\) preserves orientation and \(-1\) where it reverses it.

## Proof

Homotopic maps induce the same map on homology, because a homotopy \(H : S^1 \times [0,1] \to S^1\) gives a chain homotopy between \(f_\#\) and \(g_\#\), and chain homotopic maps agree on homology. Functoriality gives \((g \circ f)_* = g_* \circ f_*\), and composing two multiplications by integers multiplies them. Since \(H_1(S^1) \cong \mathbb{Z}\), every endomorphism is multiplication by some integer, so \(\deg\) is well defined. The geometric count agrees with the algebraic one because both compute the local degree sum over a regular value, and that sum is invariant under homotopy.

## Worked example

Let \(f(z) = z^2\) on the unit circle and take \(y = 1\). The preimages are \(z = 1\) and \(z = -1\). Near \(z = 1\), writing \(z = e^{i\theta}\) with small \(\theta\), \(f = e^{2i\theta}\), so the map is locally \(\theta \mapsto 2\theta\) and preserves orientation: \(+1\). Near \(z = -1\), write \(z = -e^{i\theta} = e^{i(\pi + \theta)}\), then \(f = e^{2i(\pi+\theta)} = e^{2i\theta}\), again orientation preserving: \(+1\).

**Answer.** \(\deg(z \mapsto z^2) = 1 + 1 = 2\), matching \(f_*\) doubling the generator of \(H_1(S^1)\).

**Check.** The same count at \(y = -1\) gives the two preimages \(e^{i\pi/2}\) and \(e^{3i\pi/2}\), again both \(+1\), total \(2\). A degree computed at two different regular values must agree, and it does.

### Counterexample

Degree is only defined for maps between closed oriented manifolds of the same dimension. The inclusion \(i : S^1 \hookrightarrow S^2\) of the equator is not null-homotopic in any naive sense one might hope to detect this way, yet \(H_1(S^2) = 0\), so \(i_* = 0\) on \(H_1\) and there is no integer to read. The lesson: "degree" is not a property of an arbitrary continuous map between spheres, and a map can be topologically non-trivial while every same-dimension degree count is unavailable.
