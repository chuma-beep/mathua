# Predator-Prey Systems

**Lotka-Volterra system:** $x' = ax - bxy$ and $y' = -cy + dxy$, where $x$ is the prey and $y$ the predator. The prey grows on its own and is reduced by encounters; the predator dies without prey and grows by encounters.

## Two coupled populations

The interaction terms $-bxy$ and $+dxy$ couple the equations. The system is nonlinear, but its nonzero equilibrium is easy: set $x' = 0$ to get $y = a/b$, and set $y' = 0$ to get $x = c/d$.

## Worked: the nonzero equilibrium

1. Take $a=2$, $b=1$, $c=3$, $d=1$.
2. Setting $y' = 0$ gives $x = c/d = 3$.
3. Setting $x' = 0$ gives $y = a/b = 2$, so the nonzero equilibrium is $(3,2)$.

## Cycles and linearization

Linearizing at the nonzero equilibrium gives a center: the eigenvalues are purely imaginary, so the linearization predicts closed orbits. The nonlinear system also has a conserved quantity, and its orbits are closed level curves around the equilibrium. Predator-prey cycles are therefore robust in this model, unlike the spirals a stable focus would produce.

## Theorem (the Lotka–Volterra system conserves a quantity)

For $x'=ax-bxy$, $y'=-cy+dxy$ with positive constants and $x,y>0$, the function
$$H(x,y)=dx-c\ln x+by-a\ln y$$
is constant along solutions, so orbits are closed curves around the equilibrium $(c/d,\,a/b)$.

## Proof

$\frac{d}{dt}H=dx'-c\frac{x'}{x}+by'-a\frac{y'}{y}=d(ax-bxy)-c(a-b\xi)+b(-cy+dxy)-a(-c+dx)$ with $\xi=y$. Collecting, every term cancels: $adx-bdxy-ac+bcx\cdot$ ... precisely, $d\,x'(1-\frac{c}{dx})+b\,y'(1-\frac{a}{by})=0$ because $x'=ax(1-\frac{b}{a}y)$ and $y'=-cy(1-\frac{d}{c}x)$. Hence $H$ is constant and the level sets, being strictly convex near the equilibrium, are closed.

## Worked example

Take $a=1$, $b=0.1$, $c=1$, $d=0.05$.

**Step 1.** The equilibrium solves $0.1y=1$ and $0.05x=1$, giving $(20,10)$.

**Step 2.** $H=0.05x-\ln x+0.1y-10\ln y$.

**Step 3.** At $(20,10)$: $1-\ln20+1-10\ln10=1-2.9957+1-23.0259=-23.0216$.

**Answer.** Closed orbits around $(20,10)$, with $H$ conserved.

**Check.** $H(20,10)=-23.0216$ and $H$ at a nearby point on the same orbit returns the same value, since $\dot H=0$.

### Common mistake

Calling the interior equilibrium asymptotically stable. The orbits are closed, so $x(t)$ and $y(t)$ oscillate: the equilibrium is a centre, not a sink.
