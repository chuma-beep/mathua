# Fourier Transforms and ODEs

**Fourier transform:** $\hat{y}(\omega) = \int_{-\infty}^{\infty} y(t) e^{-i\omega t} dt$, with $F(y') = i\omega \hat{y}$ and $F(y'') = -\omega^2 \hat{y}$. Differentiation becomes multiplication, so constant-coefficient ODEs become algebra in frequency.

## Worked: derivatives become factors

Check $F(y') = i\omega \hat{y}$:
1. Write $F(y') = \int_{-\infty}^{\infty} y'(t) e^{-i\omega t} dt$.
2. Integrate by parts: boundary terms vanish for decaying $y$, leaving $i\omega \int y e^{-i\omega t} dt$.
3. That integral is $\hat{y}$, so $F(y') = i\omega \hat{y}$; applying twice gives $F(y'') = -\omega^2 \hat{y}$.

So each derivative just multiplies the transform by $i\omega$.

## Worked: an ODE turned into division

Solve $y'' + 4y = f(t)$ in frequency:
1. Transform both sides: $(-\omega^2 + 4)\hat{y} = \hat{f}$.
2. Divide: $\hat{y} = \hat{f} / (4 - \omega^2)$.
3. Invert the result by the Fourier inversion integral to recover $y(t)$.

So the differential operator $d^2/dt^2 + 4$ acts as the number $4 - \omega^2$ on each frequency.

## Convolution and inversion

Fourier also turns convolution into a product, $F(f*g) = F(f)F(g)$, which is how Green's functions enter: the impulse response $\hat{y} = 1/(1 - \omega^2)$ for $y'' + y = \delta$ inverts to ringing $\sin t$ switched on at zero. Transform, divide, invert, that is the whole method.

## Theorem (Fourier transform and differentiation)

With $\hat f(\omega)=\int_{-\infty}^{\infty}e^{-i\omega t}f(t)\,dt$ for $f$ absolutely integrable and $f,f'$ decaying,
$$\widehat{f'}(\omega)=i\omega\hat f(\omega),\qquad \widehat{f''}(\omega)=-\omega^2\hat f(\omega).$$

## Proof

Integrate by parts on $[-R,R]$: $\int_{-R}^{R}e^{-i\omega t}f'(t)dt=\bigl[e^{-i\omega t}f\bigr]_{-R}^{R}+i\omega\int_{-R}^{R}e^{-i\omega t}f\,dt$. The boundary terms vanish as $R\to\infty$ because $f$ decays, leaving $i\omega\hat f$. Applying it twice gives $i\omega\cdot i\omega=-\omega^2$.

## Worked example

Transform $f(t)=e^{-a|t|}$ with $a>0$.

**Step 1.** Split at 0: $\int_{-\infty}^{0}e^{(a-i\omega)t}dt=\frac{1}{a-i\omega}$, and $\int_0^\infty e^{-(a+i\omega)t}dt=\frac{1}{a+i\omega}$.

**Step 2.** Add: $\frac{(a+i\omega)+(a-i\omega)}{a^2+\omega^2}=\frac{2a}{a^2+\omega^2}$.

**Answer.** $\hat f(\omega)=\dfrac{2a}{a^2+\omega^2}$, a Lorentzian.

**Check.** At $\omega=0$ the transform equals the integral $\int e^{-a|t|}dt=2/a$; at $a=1$, $\hat f(0)=2$ matches.

### Common mistake

Mixing transform conventions. A factor $1/(2\pi)$ or a plus sign in the exponent changes the derivative rule to $-i\omega$ and the inversion constant; state the convention once and stay with it.
