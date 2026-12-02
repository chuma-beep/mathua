# Mixing Problems

**Mixing problem:** A tank of volume $V$ receives brine at rate $r$ with concentration $c$, and the well-mixed solution leaves at the same rate. The amount of salt $Q(t)$ satisfies $Q' = rc - rQ/V$.

## Rate in minus rate out

The inflow delivers salt at $rc$ kilograms per minute. The outflow carries the current concentration $Q/V$, so it removes salt at $rQ/V$. The difference is the rate of change of $Q$, a first-order linear equation with constant coefficients.

## Worked: a brine tank

1. A 100-litre tank receives 0.2 kg/L at 5 L/min and drains at 5 L/min.
2. The equation is $Q' = 1 - Q/20$.
3. The limiting amount solves $0 = 1 - Q/20$, so $Q = 20$ kg.

## The limiting amount

At equilibrium the concentration in the tank equals the inflow concentration, so $Q = Vc$ regardless of the flow rate. The solution approaches that value exponentially with time constant $V/r$: faster flow reaches the limit sooner but does not change the limit. If the inflow and outflow rates differ, the volume changes and the equation gains a time-dependent coefficient.

## Theorem (the one-tank mixing model)

A tank holds volume $V$ (constant when inflow and outflow rates agree), with solute mass $Q(t)$. If solution of concentration $c_{in}$ enters at rate $r$ and the tank is well mixed, then
$$Q'=rc_{in}-\frac{r}{V}Q,$$
a linear equation whose solution relaxes exponentially to the equilibrium $Vc_{in}$.

## Proof

Mass enters at $rc_{in}$ per unit time and leaves at $r\cdot(Q/V)$ because the outflow carries the well-mixed concentration $Q/V$. Conservation of solute gives the displayed equation, which is linear with $P=r/V$ and $Q_{source}=rc_{in}$; the integrating factor $e^{rt/V}$ yields $Q=Vc_{in}+\bigl(Q_0-Vc_{in}\bigr)e^{-rt/V}$, which tends to $Vc_{in}$ as $t\to\infty$.

## Worked example

A 100 L tank starts with 10 kg of salt; brine with 0.2 kg/L enters at 5 L/min and the mixture leaves at 5 L/min.

**Step 1.** $V=100$, $r=5$, $c_{in}=0.2$, so $Q'=1-\frac{Q}{20}$.

**Step 2.** The equilibrium is $Q=20$; with $Q_0=10$, $Q=20-10e^{-t/20}$.

**Step 3.** At $t=20$ min, $Q=20-10e^{-1}=20-3.679=16.321$ kg.

**Answer.** $Q(t)=20-10e^{-t/20}$, so 16.32 kg after 20 minutes.

**Check.** $Q'=0.5e^{-t/20}$ and $1-Q/20=1-1+0.5e^{-t/20}=0.5e^{-t/20}$ agree; $Q(0)=10$.

### Common mistake

Writing $Q'=r(c_{in}-Q)$ and dropping the division by $V$. The outflow removes a fraction $r/V$ of the mass per unit time, not $r$.
