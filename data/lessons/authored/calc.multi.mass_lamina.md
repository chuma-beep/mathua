# The mass of a lamina

## Density times area

A flat plate with a uniform density has a mass equal to the density multiplied by its area. The units multiply the same way: mass per unit area times area leaves mass.

That is the whole computation when the density is constant, and it is the case worth recognising so that the calculus is reserved for the cases that need it.

## When the density varies

A real plate is rarely uniform, and the mass is then the double integral of the density over the region. The integral is the limit of a sum of small pieces, each with its own local density, which is why it generalises the multiplication rather than replacing it.

Reading a double integral of a density as a mass is what makes the multivariable integral physical rather than formal.

## Reading the units

The integral of a density over an area has units of mass, and the integral of a density over a length has units of mass as well, over a different shape. The units are the check that the right kind of integral was set up: an area integral of a linear density would not be a mass.

Checking the units before integrating is fast, and it catches a wrong measure more often than the algebra does.

## Theorem (mass of a lamina)

If a lamina occupies a region $D$ and has continuous area density $\rho(x,y)$, its mass is
$$m=\iint_D \rho(x,y)\,dA.$$

## Proof

Partition $D$ into small cells $D_i$ of area $\Delta A_i$. Because $\rho$ is continuous, on each cell it takes values between $m_i$ and $M_i$, so the mass of that cell lies between $m_i\Delta A_i$ and $M_i\Delta A_i$. Summing gives
$$\sum m_i\Delta A_i\le m\le\sum M_i\Delta A_i .$$
Refining the partition makes both sums converge to the Riemann integral of $\rho$ over $D$, because $\rho$ is continuous on a closed bounded region. The mass is squeezed between two sequences with the same limit, so it equals that integral.

## Worked example

A lamina occupies the unit disc $D=\{x^2+y^2\le1\}$ with density $\rho(x,y)=1+x$. Find its mass.

**Step 1.** Split the integral:
$$m=\iint_D 1\,dA+\iint_D x\,dA=\pi+\iint_D x\,dA.$$

**Step 2.** Use symmetry: $D$ is invariant under $(x,y)\mapsto(-x,y)$, and $x$ changes sign, so $\iint_D x\,dA=0$.

**Step 3.** Conclude $m=\pi$.

**Answer.** The mass is $\pi$ in the units of the density.

**Check.** On $D$ the density lies between $1-1=0$ and $1+1=2$, so the mass must lie in $[0,2\pi]$; $\pi$ does. Direct polar evaluation confirms: $\int_0^{2\pi}\int_0^1(1+r\cos\theta)r\,dr\,d\theta=\pi+0$.

### Common mistake

Assuming $\rho=1+x$ makes the disc heavier on average than $\rho=1$. It does not: the heavier half and the lighter half balance exactly, and the mass equals the uniform case.
