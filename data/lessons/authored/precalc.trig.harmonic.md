# Harmonic motion

Simple harmonic motion is a sinusoidal displacement with a fixed amplitude, period and phase. Springs, pendulums and alternating currents all follow the same model.

## The model

Displacement equals amplitude times cosine of angular frequency times time plus phase, optionally shifted by an equilibrium offset.

## Period and frequency

The period is two pi divided by the angular frequency and the frequency is its reciprocal, so period and frequency carry the same information.

## Reading parameters

The maximum displacement is the amplitude, the equilibrium is the midline and the starting position is the value at time zero.

To check your understanding, write the cosine, divide two pi and read the amplitude.

Harmonic motion is the projection of uniform circular motion onto a line.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (combining sine and cosine of one frequency)

For real $A,B$ not both zero, $A\cos\omega t+B\sin\omega t=R\cos(\omega t-\varphi)$ with $R=\sqrt{A^2+B^2}$ and $\varphi=\operatorname{atan2}(B,A)$, so the sum is a single sinusoid of the same frequency with amplitude $R$.

## Proof

Expand the right side: $R\cos(\omega t-\varphi)=R\cos\omega t\cos\varphi+R\sin\omega t\sin\varphi$. Matching coefficients needs $R\cos\varphi=A$ and $R\sin\varphi=B$, which is solvable exactly when $R^2=A^2+B^2$; then $\varphi$ is the angle whose cosine and sine are $A/R$ and $B/R$. Uniqueness up to $2\pi$ follows because the pair $(\cos\varphi,\sin\varphi)$ determines $\varphi$ on the circle.

## Worked example

Write $3\cos t+4\sin t$ as a single cosine and evaluate it at $t=0$.

**Step 1.** $R=\sqrt{9+16}=5$.

**Step 2.** $\cos\varphi=\frac35$, $\sin\varphi=\frac45$, so $\varphi=\arctan\frac43\approx 0.9273$.

**Step 3.** $3\cos t+4\sin t=5\cos(t-0.9273)$.

**Answer.** Amplitude $5$, phase $0.9273$; at $t=0$ the value is $5\cos(0.9273)=3$.

**Check.** $5\cos\varphi=5\cdot\frac35=3$ and $5\sin\varphi=5\cdot\frac45=4$, so the coefficients match, and directly at $t=0$ the original expression is $3$.

### Common mistake

Taking the amplitude as $A+B=7$. The amplitude is the length $\sqrt{A^2+B^2}$, which is $5$ here; the value $7$ is never attained, since the maximum of $3\cos t+4\sin t$ is $5$.
