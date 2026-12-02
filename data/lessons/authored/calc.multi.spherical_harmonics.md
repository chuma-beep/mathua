# Spherical harmonics in three dimensions

Spherical harmonics are the eigenfunctions of the angular part of the Laplacian on the sphere.

## Separating the sphere

Writing \(u=R(r)Y(\theta,\phi)\) splits the Laplacian into a radial part and an angular part.

The angular equation carries the eigenvalue \(l(l+1)\) for a nonnegative integer \(l\). The radial factor then grows like \(r^{l}\) or decays like \(r^{-l-1}\).

For \(l=1\) the eigenvalue is 2 and the radial powers are \(r\) and \(r^{-2}\). For \(l=2\) the eigenvalue is 6.

## The spherical harmonics

For each \(l\) there are \(2l+1\) functions \(Y_{lm}\), with \(m\) from \(-l\) to \(l\).

They are orthonormal on the sphere, so the integral of \(Y_{lm}\) against the conjugate of \(Y_{l'm'}\) is 1 when the labels agree. The degree \(l=1\) therefore gives three functions, the coordinate functions themselves.

## The first few harmonics

The constant harmonic is \(1/\sqrt{4\pi}\), about 0.2821, whose square integrates to 1 over the sphere of area \(4\pi\).

The harmonics with \(l=1\) are proportional to \(x\), \(y\) and \(z\) on the sphere. The one for \(z\) is \(\sqrt{3/(4\pi)}\cos\theta\), about \(0.4886\cos\theta\).

At the north pole that is 0.4886. At the equator it is zero.

The degree sets the eigenvalue. The order separates the functions within a degree.

## Theorem (spherical harmonics diagonalise the spherical Laplacian)

On the unit sphere, $\Delta_{S^2}Y_{lm}=-l(l+1)Y_{lm}$ for
$Y_{lm}(\theta,\phi)=N_{lm}P_l^{m}(\cos\theta)e^{im\phi}$, and the family is orthonormal in
$L^2(S^2)$.

## Proof

Separate $\Delta u=0$ in spherical coordinates with $u=R(r)Y(\theta,\phi)$. The radial equation
forces $r^2R''+2rR'-l(l+1)R=0$, hence $R=r^{l}$ or $r^{-l-1}$, and the angular equation is the
eigenvalue problem $\Delta_{S^2}Y=-l(l+1)Y$. Single-valuedness in $\phi$ forces $m$ integral, and
smoothness at the poles forces $|m|\le l$. Orthogonality comes from the self-adjointness of
$\Delta_{S^2}$ on the compact sphere.

## Worked example

Check the normalisation of $Y_{10}$.

**Step 1.** With $l=1,m=0$: $P_1^0(\cos\theta)=\cos\theta$ and
$Y_{10}=\sqrt{\frac{3}{4\pi}}\cos\theta$.

**Step 2.** Integrate over the sphere with $dS=\sin\theta\,d\theta\,d\phi$:
$\int|Y_{10}|^2dS=\frac{3}{4\pi}\int_0^{2\pi}d\phi\int_0^{\pi}\cos^2\theta\sin\theta\,d\theta$.

**Step 3.** $\int_0^{\pi}\cos^2\theta\sin\theta\,d\theta=\big[-\frac{\cos^3\theta}{3}\big]_0^{\pi}
=\frac23$.

**Answer.** $\frac{3}{4\pi}\cdot2\pi\cdot\frac23=1$, so $Y_{10}$ is a unit vector in $L^2(S^2)$.

**Check.** The eigenvalue: $\Delta_{S^2}\cos\theta=-2\cos\theta$, consistent with $-l(l+1)=-2$.
Directly, $\frac{1}{\sin\theta}\frac{d}{d\theta}\big(\sin\theta\frac{d}{d\theta}\cos\theta\big)
=\frac{1}{\sin\theta}(-\sin\theta\cos\theta)=-\cos\theta$ times 2. Yes.

### Common mistake

Treating $l$ as a continuous separation constant. Only $l=0,1,2,\dots$ give functions smooth at
the poles, and that is why the spectrum is discrete.
