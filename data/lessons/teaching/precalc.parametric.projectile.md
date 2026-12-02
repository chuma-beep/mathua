# Projectile Motion

**Projectile motion:** With gravity and no air resistance, horizontal and vertical motion separate. The height is $y(t) = h + v_y t - \frac12 g t^2$ and the horizontal position is $x(t) = x_0 + v_x t$, so the path is a parabola.

## Separate horizontal and vertical motion

Gravity acts only vertically, so the horizontal velocity stays constant while the vertical velocity decreases by $g$ each second. The two equations share the time $t$, and eliminating it gives the parabolic path. Near the surface, $g \approx 9.8$ m/s², often rounded to 10 for clean numbers.

## Worked: maximum height

1. A projectile is launched vertically at $v = 20$ m/s with $g = 10$ m/s².
2. The height is $y = 20t - 5t^2$.
3. The vertex is at $t = v/g = 2$, and $y(2) = 40 - 20 = 20$ m.

## Range and time of flight

For a launch at angle $\theta$, $v_x = v\cos\theta$ and $v_y = v\sin\theta$. The time of flight is $2v_y/g$ when the landing height equals the launch height, and the range is $v_x$ times that time, $v^2\sin(2\theta)/g$. The maximum range at fixed speed occurs at 45 degrees.

## Theorem (range and maximum height)

For launch speed $v_0$ at angle $\alpha$ from height $0$, with gravity $g$,
$$R=\frac{v_0^2\sin2\alpha}{g},\qquad H=\frac{v_0^2\sin^2\alpha}{2g}.$$

## Proof

The vertical motion $y=v_0\sin\alpha\,t-\frac12gt^2$ returns to zero at $t=2v_0\sin\alpha/g$; substituting into $x=v_0\cos\alpha\,t$ gives $R$ after using $2\sin\alpha\cos\alpha=\sin2\alpha$. The maximum height occurs when the vertical velocity vanishes, at $t=v_0\sin\alpha/g$, and substitution gives $H$.

## Worked example

Launch at $v_0=20$ m/s, $\alpha=45^\circ$, $g=9.8$.

**Step 1.** Range: $\sin90^\circ=1$, so $R=400/9.8\approx40.82$ m.

**Step 2.** Height: $\sin^245^\circ=\frac12$, so $H=400(0.5)/19.6\approx10.20$ m.

**Answer.** About $40.8$ m of range and $10.2$ m of height.

**Check.** Flight time $2(20)(0.7071)/9.8\approx2.89$ s, and horizontal speed $14.14$ m/s gives $2.89(14.14)\approx40.8$ m.

### Common mistake

Using $\sin\alpha$ where the doubled angle belongs in the range formula halves the answer at $45^\circ$, where the range is largest.
