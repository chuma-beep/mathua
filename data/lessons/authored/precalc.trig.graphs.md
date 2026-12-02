# Graphs of sine and cosine

The graphs of sine and cosine are waves with the same shape shifted by a quarter turn. Amplitude, period, phase shift and midline describe every transformation.

## Parameters

The coefficient in front sets the amplitude, the coefficient of the angle sets the period, the constant inside sets the phase shift and the constant outside sets the midline.

## Five key points

One period is divided into four equal parts at which the wave reaches its midline, maximum, midline, minimum and midline again.

## Phase shift

A shift inside the angle moves the wave horizontally. Factoring the frequency out of the angle reveals the shift with the correct sign.

To check your understanding, read the amplitude, mark the midline and factor the frequency.

Sketch one period from five key points and repeat it by translation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (period, amplitude and phase)

For $y=A\sin(\omega x-\varphi)+k$ with $A\ne0$ and $\omega>0$: the amplitude is $|A|$, the period is $\frac{2\pi}{\omega}$, the phase shift is $\frac{\varphi}{\omega}$ to the right, and the midline is $y=k$. Sine and cosine have period $2\pi$ in $x$; tangent has period $\pi$.

## Proof

$\sin$ repeats when its argument advances by $2\pi$, so $\omega(x+T)=\omega x+2\pi$ gives $T=\frac{2\pi}{\omega}$, and no smaller positive $T$ works because sine has no smaller period. The factor $A$ multiplies every value, so the range is $[k-|A|,k+|A|]$; the shift moves the whole graph by $\frac{\varphi}{\omega}$ because the argument vanishes at $x=\frac{\varphi}{\omega}$. For tangent, $\tan(x+\pi)=\tan x$ and $\pi$ is minimal.

## Worked example

Describe $y=3\sin\left(2x-\frac{\pi}{3}\right)$ and give its zeros.

**Step 1.** Amplitude $3$; period $\frac{2\pi}{2}=\pi$; phase shift $\frac{\pi/3}{2}=\frac{\pi}{6}$ to the right; midline $y=0$.

**Step 2.** Zeros where $2x-\frac{\pi}{3}=k\pi$, that is $x=\frac{\pi}{6}+\frac{k\pi}{2}$.

**Answer.** Amplitude $3$, period $\pi$, shift $\frac{\pi}{6}$ right, zeros at $x=\frac{\pi}{6}+\frac{k\pi}{2}$.

**Check.** At $x=\frac{\pi}{6}$ the argument is $0$ and $y=0$, a zero as predicted; at $x=\frac{\pi}{6}+\frac{\pi}{4}$ the argument is $\frac{\pi}{2}$ and $y=3$, the maximum, which is a quarter period after the zero.

### Common mistake

Reading the phase shift as $\frac{\pi}{3}$ instead of dividing by $\omega$. Factoring as $2\left(x-\frac{\pi}{6}\right)$ shows the true shift, and using $\frac{\pi}{3}$ would put the first zero at the wrong place.
