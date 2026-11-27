# Principal values and branch cuts

The logarithm of a nonzero complex number is not a function until a range for the angle is chosen. The same is true of every fractional power and every inverse trigonometric function. A branch is that choice, a branch cut is the set where the choice cannot be made continuously, and the principal value is the standard choice with the cut on the negative real axis. This lesson fixes the conventions, computes the jump across the cut and explains why no continuous logarithm exists on the punctured plane.

## Argument and the principal logarithm

**Definition.** For \(z = x + iy \ne 0\), the **argument** of \(z\) is the set of angles

\[
\arg z = \{\, \theta \in \mathbb{R} : z = |z|(\cos\theta + i\sin\theta) \,\}.
\]

Any two elements of \(\arg z\) differ by an integer multiple of \(2\pi\). The **principal argument** is the representative in the half-open interval

\[
\operatorname{Arg} z \in (-\pi, \pi].
\]

The endpoint convention matters. The negative real axis is assigned the angle \(\pi\), not \(-\pi\), so \(\operatorname{Arg}(-1) = \pi\). With the open interval \((-\pi, \pi)\) the argument of \(-1\) would be undefined, and that is exactly the point where the cut is placed. In degrees the same range is \((-180^\circ, 180^\circ]\), and the practice for this concept reports angles in degrees. The conversion is \(180^\circ = \pi\), so an angle of \(-135^\circ\) is \(-3\pi/4\) radians.

The **principal logarithm** is

\[
\operatorname{Log} z = \ln|z| + i\operatorname{Arg} z, \qquad z \ne 0.
\]

Its real part is the ordinary real logarithm of the modulus, and its imaginary part is the principal argument. The exponential identity

\[
e^{\operatorname{Log} z} = e^{\ln|z|} e^{i\operatorname{Arg} z} = |z| e^{i\operatorname{Arg} z} = z
\]

holds for every nonzero \(z\). The function \(\operatorname{Log}\) is holomorphic on the slit plane \(\mathbb{C} \setminus (-\infty, 0]\), because \(\operatorname{Arg}\) is locally constant plus a continuous branch of the angle there.

**Example.** The four values

\[
\operatorname{Log}(-1) = i\pi, \qquad
\operatorname{Log}(i) = \frac{i\pi}{2}, \qquad
\operatorname{Log}(1+i) = \frac{1}{2}\ln 2 + \frac{i\pi}{4}, \qquad
\operatorname{Log}(-1-i) = \frac{1}{2}\ln 2 - \frac{3\pi i}{4}
\]

use the same formula. For \(-1-i\), the point lies in the third quadrant and its angle is \(-3\pi/4\), not \(5\pi/4\), because the principal range excludes \(5\pi/4\).

**Non-example.** There is no continuous function \(L : \mathbb{C}^{\times} \to \mathbb{C}\) with \(e^{L(z)} = z\) for every \(z \ne 0\). If such an \(L\) existed, then \(L(e^{i\theta})\) would be a continuous logarithm of \(e^{i\theta}\), so

\[
L(e^{i\theta}) = i\theta + 2\pi i k(\theta)
\]

for a continuous integer-valued function \(k\). A continuous integer-valued function on the connected interval \([0, 2\pi]\) is constant, so \(L(e^{2\pi i}) - L(e^{0}) = 2\pi i\). But \(e^{2\pi i} = e^{0} = 1\), so the left side is \(0\). The contradiction is the winding of the circle around the origin.

## The branch cut and the jump

A **branch cut** for the logarithm is a curve removed from the domain so that the remaining set is simply connected and does not wind around the origin. For the principal logarithm the cut is the negative real axis, including the origin:

\[
(-\infty, 0] = \{\, z = -r : r \ge 0 \,\}.
\]

The cut is where \(\operatorname{Arg}\) jumps. Approach a negative real point \(-r\), with \(r > 0\), from above and from below:

\[
z_{+} = -r + i\varepsilon, \qquad z_{-} = -r - i\varepsilon.
\]

As \(\varepsilon \to 0^{+}\), the point \(z_{+}\) lies in the second quadrant and \(\operatorname{Arg} z_{+} \to \pi\). The point \(z_{-}\) lies in the third quadrant and \(\operatorname{Arg} z_{-} \to -\pi\). Therefore

\[
\lim_{\varepsilon \to 0^{+}} \operatorname{Log} z_{+}
= \ln r + i\pi, \qquad
\lim_{\varepsilon \to 0^{+}} \operatorname{Log} z_{-}
= \ln r - i\pi.
\]

The two limits differ by

\[
(\ln r + i\pi) - (\ln r - i\pi) = 2\pi i.
\]

The principal logarithm is defined at the point \(-r\) itself and equals \(\ln r + i\pi\), but it is not continuous there: the value from below approaches the same point with the other sign of the imaginary part. The jump computation is a derivation from the two one-sided limits and the range convention. The result is exactly one period of the exponential, which is why the exponential cannot detect it.

**Example.** On the circle \(|z| = 5\), the cut meets the circle at exactly one point, \(z = -5\). Every other point of the circle has an argument strictly between \(-\pi\) and \(\pi\), so \(\operatorname{Log}\) is continuous along the circle except at that point. The point \(-5\) is on the cut, and the two one-sided limits differ by \(2\pi i\).

**Counterexample.** The negative real axis is not the only possible cut. On the domain \(\mathbb{C} \setminus [0, \infty)\), define a branch \(\ell\) whose argument lies in \((0, 2\pi)\). It is continuous on that slit plane and agrees with \(\operatorname{Log}\) only on the upper half-plane. Moving the cut moves the discontinuity. The statement "the branch cut of the logarithm is the negative real axis" is a statement about the principal branch, not about every branch.

## Branches on domains

Let \(\Omega \subseteq \mathbb{C}^{\times}\) be a connected open set. A **branch of the logarithm** on \(\Omega\) is a continuous function \(\ell : \Omega \to \mathbb{C}\) such that

\[
e^{\ell(z)} = z \qquad \text{for every } z \in \Omega.
\]

If \(\ell_1\) and \(\ell_2\) are two branches on \(\Omega\), then \(\ell_1 - \ell_2\) is continuous and takes values in \(2\pi i\mathbb{Z}\). Since \(\Omega\) is connected, the difference is a constant \(2\pi i k\). Every branch on a domain where one branch exists is therefore a constant multiple of \(2\pi i\) away from it. On the slit plane \(\mathbb{C} \setminus (-\infty, 0]\), the branches are exactly

\[
\ell(z) = \operatorname{Log} z + 2\pi i k, \qquad k \in \mathbb{Z}.
\]

**Theorem.** A branch of the logarithm exists on a simply connected domain \(\Omega \subseteq \mathbb{C}^{\times}\).

*Proof sketch.* Fix \(z_0 \in \Omega\) and define

\[
\ell(z) = \ln|z_0| + i\operatorname{Arg} z_0 + \int_{z_0}^{z} \frac{dw}{w},
\]

where the integral is along any path in \(\Omega\). The integral is independent of the path because \(1/w\) is holomorphic on \(\Omega\) and \(\Omega\) is simply connected, so the integral around every closed loop vanishes by Cauchy's theorem. The resulting function is holomorphic with \(\ell'(z) = 1/z\). Hence

\[
\frac{d}{dz}\bigl(z e^{-\ell(z)}\bigr)
= e^{-\ell(z)} - z e^{-\ell(z)} \ell'(z) = 0,
\]

so \(z e^{-\ell(z)}\) is constant. Choosing the constant to match the value at \(z_0\) gives \(e^{\ell(z)} = z\). \(\square\)

The slit plane \(\mathbb{C} \setminus (-\infty, 0]\) is simply connected, and \(\operatorname{Log}\) is the branch on it. The punctured plane \(\mathbb{C}^{\times}\) is not simply connected, and the winding argument above shows that no branch exists there. The cut is the price of making the domain simply connected.

**Misconception.** The identity \(\operatorname{Log}(zw) = \operatorname{Log} z + \operatorname{Log} w\) is false in general. Take \(z = w = -1\). Then \(zw = 1\), so

\[
\operatorname{Log}(zw) = \operatorname{Log} 1 = 0,
\]

while

\[
\operatorname{Log}(-1) + \operatorname{Log}(-1) = i\pi + i\pi = 2\pi i.
\]

The sum is a logarithm of \(zw\), because its exponential is \(1\), but it is not the principal logarithm. The correct statement is

\[
\operatorname{Log}(zw) = \operatorname{Log} z + \operatorname{Log} w + 2\pi i k
\]

for an integer \(k\) that depends on \(z\) and \(w\). The same correction applies to \(\operatorname{Arg}(zw) = \operatorname{Arg} z + \operatorname{Arg} w\) modulo \(2\pi\), and to every fractional power defined through the logarithm.

## Connections and related ideas

A branch of the logarithm is the local inverse of the exponential, and the obstruction to a global inverse is the fundamental group of the punctured plane. The same cut appears in the definitions of \(z^\alpha\), \(\arcsin\) and \(\arctan\), in the residue theorem when a contour crosses a cut and in the monodromy of a multivalued function. Moving the cut changes the branch but not the multivalued function.
