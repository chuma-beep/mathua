# Inverse trigonometric functions

Inverse trigonometric functions return an angle for a given ratio. Each has a restricted range so that it is one-to-one.

## Principal ranges

Arcsine returns angles from minus pi over two to pi over two, arccosine from zero to pi and arctangent from minus pi over two to pi over two.

## Composition

The composition of a trigonometric function with its inverse returns the input only inside the principal range. Outside it, the result is the reference angle.

## Solving equations

An inverse function gives one solution. The periodic symmetry of the trigonometric function supplies the others.

To check your understanding, recall the range, apply the inverse and find the principal value.

The restricted range is what makes the inverse a function rather than a relation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (principal branches)

$\arcsin$ has domain $[-1,1]$ and range $\left[-\frac{\pi}{2},\frac{\pi}{2}\right]$; $\arccos$ has domain $[-1,1]$ and range $[0,\pi]$; $\arctan$ has domain $\mathbb{R}$ and range $\left(-\frac{\pi}{2},\frac{\pi}{2}\right)$. On those ranges each is the exact inverse of its function, so $\arcsin(\sin x)=x$ only when $x$ already lies in the range of $\arcsin$.

## Proof

On $\left[-\frac{\pi}{2},\frac{\pi}{2}\right]$ the sine is strictly increasing, because its derivative $\cos x\ge0$ and vanishes only at the endpoints, so it is injective there and its image is $[-1,1]$. Restricting to that interval makes the inverse single-valued. The other two branches are justified the same way: cosine is strictly decreasing on $[0,\pi]$, and tangent is strictly increasing with derivative $\sec^2x>0$ on $\left(-\frac{\pi}{2},\frac{\pi}{2}\right)$.

## Worked example

Evaluate $\arccos\left(-\frac12\right)$ and $\arcsin\left(\sin\frac{5\pi}{6}\right)$.

**Step 1.** $\cos\frac{2\pi}{3}=-\frac12$ and $\frac{2\pi}{3}\in[0,\pi]$, so $\arccos\left(-\frac12\right)=\frac{2\pi}{3}$.

**Step 2.** $\sin\frac{5\pi}{6}=\frac12$, and $\frac{5\pi}{6}\notin\left[-\frac{\pi}{2},\frac{\pi}{2}\right]$, so cancel the sine with the principal branch: $\arcsin\frac12=\frac{\pi}{6}$.

**Answer.** $\frac{2\pi}{3}$ and $\frac{\pi}{6}$.

**Check.** $\cos\frac{2\pi}{3}=-\frac12$ exactly, and $\sin\frac{\pi}{6}=\frac12=\sin\frac{5\pi}{6}$, so both values are correct while only the second shows the branch correction.

### Common mistake

Concluding $\arcsin\left(\sin\frac{5\pi}{6}\right)=\frac{5\pi}{6}$. That value is outside the range of arcsine; the answer must lie in $\left[-\frac{\pi}{2},\frac{\pi}{2}\right]$, and it is $\frac{\pi}{6}$.
