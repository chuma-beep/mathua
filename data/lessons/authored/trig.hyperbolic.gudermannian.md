# The Gudermannian angle

The Gudermannian function converts a hyperbolic angle into an ordinary angle by \(gd(u) = 2\arctan(e^{u}) - \pi/2\).

## Defining the angle

The definition is equivalent to two others that are easier to use: \(\sin(gd\,u) = \tanh u\) and
\(\tan(gd\,u) = \sinh u\). At \(u = 0\) both give 0, since the hyperbolic tangent and sine are 0
there, so the Gudermannian fixes the origin. The function is odd and increases from \(-\pi/2\) to
\(\pi/2\) as \(u\) runs over the whole line. Hyperbolic distance and circular angle are the same
quantity seen through two different measures.

## Degrees from a hyperbolic input

Every hyperbolic value produces one angle between -90 and 90 degrees. For \(u = 1\),
\(\tanh 1 \approx 0.7616\), so the angle with that sine is about 49.60 degrees. For \(u = 2\),
\(\tanh 2 \approx 0.9640\), so the angle is about 74.59 degrees. Small inputs behave almost
linearly: \(u = 0.1\) gives about 5.72 degrees, close to the 5.73 degrees of 0.1 radian, because
small hyperbolic and circular angles agree closely.

## The tangent relation

The tangent form is the quickest check. At \(u = 1\), \(\sinh 1 \approx 1.1752\), so
\(\arctan 1.1752 \approx 49.60\) degrees, matching the sine form. At \(u = 2\),
\(\sinh 2 \approx 3.6269\), so \(\arctan 3.6269 \approx 74.59\) degrees. The two routes agree
because \(\tan(gd\,u) = \sinh u\) is an identity, not an approximation.

Use the tangent form when a calculator has no inverse hyperbolic key.

## Theorem (The Gudermannian as a bridge)

$\operatorname{gd}(x) = \arctan(\sinh x)$ satisfies $\sin(\operatorname{gd} x) = \tanh x$ and $\cos(\operatorname{gd} x) = \operatorname{sech} x$, and it maps the real line onto $(-\pi/2,\pi/2)$ bijectively.

## Proof

From $\tan\theta = \sinh x$ with $\theta = \operatorname{gd} x$, the identity $1 + \sinh^2 = \cosh^2$ gives $\sec^2\theta = \cosh^2 x$, so $\cos\theta = \operatorname{sech} x$ for $\theta$ in the principal range. Then $\sin\theta = \tan\theta\cos\theta = \sinh x\operatorname{sech} x = \tanh x$. Monotonicity and the limits come from those of arctangent composed with sinh.

## Worked example

Find the Gudermannian of $1$ and verify both relations.

**Step 1.** $\sinh 1 \approx 1.1752$, so $\theta = \arctan 1.1752 \approx 0.8658$.

**Step 2.** $\sin 0.8658 \approx 0.7616$ and $\tanh 1 \approx 0.7616$.

**Step 3.** $\cos 0.8658 \approx 0.6481$ and $\operatorname{sech} 1 \approx 0.6481$.

**Answer.** $\operatorname{gd}(1) \approx 0.8658$ rad with both identities confirmed.

**Check.** The values agree to four decimal places, and the angle lies in $(-\pi/2,\pi/2)$ as the range requires.

### Counterexample

The Gudermannian is not the inverse of the hyperbolic tangent, despite relating them. The map $\operatorname{artanh}$ takes $(-1,1)$ onto $\mathbb{R}$, while $\operatorname{gd}$ takes $\mathbb{R}$ onto a bounded interval; composing them in either order has a domain problem. The relation is $\sin(\operatorname{gd} x) = \tanh x$, an equality of functions, not of inverses.
