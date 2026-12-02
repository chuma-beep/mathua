# Logistic Growth Models

## The logistic formula

The model is P(t) = L / (1 + A e^(-kt)).
L is the carrying capacity of the environment.
A and k set the starting point and the speed of growth.

The logistic model starts like exponential growth and then bends toward a ceiling. The bend appears because the factor 1 - P/L shrinks as the population approaches L. In a restricted habitat that ceiling is usually set by food, space or waste.

## Reading the parameters

The initial population is L / (1 + A).
As t grows the exponential term vanishes and P approaches L.
A large k makes the population approach the capacity sooner.

When t is zero the term e^0 equals one, so the denominator is 1 + A and the starting value follows immediately. When t becomes large the exponential term tends to zero and the denominator tends to one, which is why the model levels off at L.

## Where growth is fastest

The steepest point of the curve is at half the carrying capacity.
Below L/2 the population grows faster each period.
Above L/2 the growth slows as the environment fills.

The growth rate is the product of k, the current population and the unused fraction of capacity. That product is largest when the population is exactly L/2. Harvesting or conservation decisions often use this point as a reference.

## Theorem (the logistic curve and its carrying capacity)

The function
$$N(t)=\frac{L}{1+Ae^{-kt}},\qquad L,A,k>0,$$
satisfies $N'=kN\left(1-\frac{N}{L}\right)$, rises from $N(0)=L/(1+A)$ to the limit $L$, has its only inflection at $N=L/2$, and is increasing with $N'>0$ throughout.

## Proof

Differentiate: $N'=L\cdot\frac{kAe^{-kt}}{(1+Ae^{-kt})^{2}}$. Since $Ae^{-kt}=\frac{L}{N}-1=\frac{L-N}{N}$, the derivative becomes $kN\cdot\frac{L-N}{L}=kN(1-N/L)$. It is positive for $0<N<L$ and zero at $N=L$. Differentiating $N'=kN(1-N/L)$ gives $N''=kN'(1-2N/L)$, which changes sign exactly where $N=L/2$.

## Worked example

$L=1000$, $A=9$, $k=0.4$.

**Step 1.** $N(0)=1000/10=100$.

**Step 2.** At $t=5$: $e^{-2}=0.135335$, so $N=1000/(1+9(0.135335))=1000/2.21802=450.8$.

**Step 3.** Inflection when $N=500$, that is $1+9e^{-0.4t}=2$, so $e^{-0.4t}=1/9$ and $t=\ln 9/0.4=2.1972/0.4=5.493$.

**Answer.** Starts at 100, reaches 451 at five hours, steepest at 5.49 hours and levels off at 1000.

**Check.** The rate at $t=0$ is $0.4\cdot100\cdot0.9=36$ per hour, and $N(0.1)\approx100+3.6=103.6$, close to $1000/(1+9e^{-0.04})=103.5$.

### Common mistake

Treating the logistic as exponential growth with a cap bolted on, which predicts $N$ passing $L/2$ before slowing; the inflection is exactly there.

## Theorem (the logistic solves its own differential equation uniquely)

The initial value problem $N'=kN(1-N/L)$, $N(0)=N_0\in(0,L)$, has the unique solution above with $A=(L-N_0)/N_0$.
