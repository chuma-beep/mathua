# Mass from a variable density

## Density as a function of position

When a rod's density changes along its length, the density is a function of the position rather than a number. A short piece of the rod has a mass approximately its density times its length, with the density read where the piece is.

That local picture is what the integral sums, and it is the reason the answer is an integral rather than a multiplication.

## Integrating along the rod

The mass is the integral of the density over the length, evaluated between the rod's ends. For a density that grows linearly from one end, the integral is a quadratic in the length, so doubling the rod quadruples the mass at a fixed density slope.

The arithmetic is the power rule, and the work is in setting up the integrand rather than in evaluating it.

## Why not multiply

Multiplying an average density by the length gives the same answer here, and the two agree whenever the average is taken correctly. But the average density is only easy when the density is a simple function, and the integral is the method that always works.

Keeping the integral as the definition and the average as a shortcut is what makes the reasoning reusable.

## Theorem (mass and centre of mass of a rod)

Let a rod occupy $[a,b]$ with continuous density $\rho(x)$. Its mass is
$$ m=\int_a^b\rho(x)\,dx, $$
and its centre of mass is
$$ \bar x=\frac1m\int_a^bx\rho(x)\,dx . $$

## Proof

Partition $[a,b]$ into pieces of length $\Delta x$. The piece at $x_i$
contributes mass approximately $\rho(x_i)\Delta x$, so the total mass is the
limit of the Riemann sums $\sum\rho(x_i)\Delta x$, which is $\int_a^b\rho$.

Each piece contributes moment approximately $x_i\rho(x_i)\Delta x$ about the
origin, so the total moment is $\int_a^bx\rho(x)$. The centre of mass is the
point where the whole mass would have to sit to give the same moment, that is
$\bar x\,m=M$, which is the stated quotient.

## Worked example

A rod on $[0,2]$ has density $\rho(x)=1+x$ grams per centimetre. Find its
mass and centre of mass.

**Step 1.** Mass:
$$ m=\int_0^2(1+x)dx=\Big[x+\frac{x^2}{2}\Big]_0^2=2+2=4 . $$

**Step 2.** Moment:
$$ M=\int_0^2x(1+x)dx=\int_0^2(x+x^2)dx=\Big[\frac{x^2}{2}+\frac{x^3}{3}\Big]_0^2
   =2+\frac83=\frac{14}{3}. $$

**Step 3.** Divide: $\bar x=\frac{14/3}{4}=\frac76\approx1.1667$.

**Answer.** $m=4$ g and $\bar x=7/6$ cm.

**Check.** Split the rod into the uniform part (density 1, mass 2, centre 1)
and the linear part (density $x$, mass 2, centre $4/3$). The weighted average
is $\frac{2\cdot1+2\cdot4/3}{4}=\frac{7}{6}$.

### Common mistake

Averaging the two centres without weights, which gives
$(1+4/3)/2=7/6$ here by coincidence but fails elsewhere, or forgetting to
divide by the mass, which reports $14/3$ as the centre.
