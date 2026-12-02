# Green's Functions

**Green's function:** for linear $Ly = f$ with boundary conditions, the impulse response $G(x, \xi)$ satisfying $LG = \delta(x - \xi)$, so that $y(x) = \int G(x, \xi) f(\xi) d\xi$. It is the inverse of the differential operator $L$.

## Worked: the jump across the spike

Integrate $G_{xx} = \delta(x - \xi)$ from $\xi^-$ to $\xi^+$:
1. $G$ itself stays continuous: no jump in value.
2. The slope kinks: $|G_x(\xi^+) - G_x(\xi^-)| = 1$, the spike bends $G$ by one unit of slope.
3. Away from $\xi$, $G_{xx} = 0$, so $G$ is two straight segments joined at that kink.

So a delta spike bends $G$ by exactly one unit of slope and nothing else.

## Worked: piecewise G on the unit interval

For $y'' = f$ with $y(0) = y(1) = 0$:
1. Straight segments vanishing at the ends give $G(x, \xi) = x(1-\xi)$ for $x < \xi$ and $\xi(1-x)$ for $x > \xi$.
2. Check the kink: slope from the right minus slope from the left is $-\xi - (1-\xi) = -1$, magnitude 1 as required.
3. Test with $f = -1$: $y(x) = -\int_0^1 G \, d\xi = x(x-1)/2$, and indeed $y'' = 1$ with $y(0) = y(1) = 0$.

So $G$ spreads each point load $f(\xi)$ into the tent shape the boundaries allow.

## Symmetry and spectra

Self-adjoint $L$ gives reciprocity $G(x, \xi) = G(\xi, x)$, and eigenfunctions expand it as $G = \sum \phi_n(x)\phi_n(\xi)/\lambda_n$, the inverse operator written one mode at a time.

## Theorem (Green's function for the Dirichlet problem)

For $-y''=f$ on $(0,1)$ with $y(0)=y(1)=0$, the Green function is
$$G(x,s)=\begin{cases}s(1-x),&s\le x,\\ x(1-s),&x\le s,\end{cases}$$
and the solution is $y(x)=\int_0^1G(x,s)f(s)\,ds$.

## Proof

For fixed $s$, $G$ is continuous at $x=s$ (both branches give $s(1-s)$), piecewise linear and vanishes at both ends. Its slope is $1-s$ for $x<s$ and $-s$ for $x>s$, so the slope jumps by $-1$ at $x=s$. Hence $-\partial_x^2G=\delta_s$ distributionally, and integrating against $f$ gives a function with $-y''=f$ and zero boundary values.

## Worked example

Take $f\equiv1$.

**Step 1.** $y(x)=\int_0^x s(1-x)\,ds+\int_x^1x(1-s)\,ds$.

**Step 2.** The first integral is $(1-x)x^2/2$ and the second is $x(1-x)^2/2$.

**Step 3.** Sum: $\frac{x(1-x)}{2}\bigl(x+1-x\bigr)=\frac{x(1-x)}{2}$.

**Answer.** $y=x(1-x)/2$, the expected parabola.

**Check.** $y''=-1$ and $y(0)=y(1)=0$.

### Common mistake

Using the same branch on both sides of $x=s$, which destroys the slope jump and the delta function.
