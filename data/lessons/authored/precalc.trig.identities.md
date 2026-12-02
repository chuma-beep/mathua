# Pythagorean identities

The Pythagorean identities follow from the unit circle. Dividing the defining identity by cosine squared or sine squared produces the tangent and cotangent forms.

## The main identity

Sine squared plus cosine squared equals one for every angle, because the point lies on the unit circle.

## Dividing through

Dividing by cosine squared gives one plus tangent squared equals secant squared. Dividing by sine squared gives one plus cotangent squared equals cosecant squared.

## Using an identity

Replace a squared trigonometric function by one minus its partner, which simplifies expressions and converts equations into a single function.

To check your understanding, square sine and cosine, divide by cosine squared and choose a replacement.

Every form is the same circle equation in different coordinates.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the core identities)

For all real $\theta$: $\sin^2\theta+\cos^2\theta=1$, $\tan\theta=\frac{\sin\theta}{\cos\theta}$ where $\cos\theta\ne0$, and the addition formulas
$$\sin(\alpha+\beta)=\sin\alpha\cos\beta+\cos\alpha\sin\beta,\qquad \cos(\alpha+\beta)=\cos\alpha\cos\beta-\sin\alpha\sin\beta,$$
from which $\sin 2\theta=2\sin\theta\cos\theta$ and $\cos 2\theta=\cos^2\theta-\sin^2\theta$.

## Proof

The Pythagorean identity is the unit-circle statement. The addition formulas follow from the rotation matrices: rotating by $\beta$ and then by $\alpha$ is rotation by $\alpha+\beta$, and the matrix product has exactly the displayed entries. Setting $\alpha=\beta=\theta$ gives the double-angle forms.

## Worked example

Given $\sin\theta=\frac35$ with $\theta$ in quadrant II, find $\cos\theta$, $\tan\theta$ and $\sin 2\theta$.

**Step 1.** $\cos^2\theta=1-\frac{9}{25}=\frac{16}{25}$, and quadrant II forces $\cos\theta=-\frac45$.

**Step 2.** $\tan\theta=\frac{3/5}{-4/5}=-\frac34$.

**Step 3.** $\sin2\theta=2\cdot\frac35\cdot\left(-\frac45\right)=-\frac{24}{25}$.

**Answer.** $\cos\theta=-\frac45$, $\tan\theta=-\frac34$, $\sin2\theta=-\frac{24}{25}$.

**Check.** $\cos2\theta=\frac{16}{25}-\frac{9}{25}=\frac{7}{25}$ and $\sin^22\theta+\cos^22\theta=\frac{576}{625}+\frac{49}{625}=1$.

### Common mistake

Writing $\sin 2\theta=2\sin\theta$. The correct double-angle form is $2\sin\theta\cos\theta$; the mistaken version would give $\frac65$, outside the range of sine.
