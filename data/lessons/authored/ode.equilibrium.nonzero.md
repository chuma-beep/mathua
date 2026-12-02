# Equilibrium points

## Where the rate is zero

An equilibrium of an autonomous equation is a value where the rate of change is zero, so a solution starting there stays there. Finding them means solving the right-hand side for zero, not integrating anything.

The equation's right-hand side depends only on the state, which is what makes this a question about values rather than about functions.

## Reading the roots off the factors

When the right-hand side is given as a product of factors, each factor being zero gives an equilibrium. A logistic model written as a rate times the state times the remaining capacity therefore has one equilibrium at zero and one at the capacity.

Factored forms are the ones to prefer, because the equilibria can be read rather than solved for.

## Which equilibrium is interesting

Zero usually means extinction or absence, and the non-zero one is the state the system tends toward. Which is stable depends on the sign of the rate on either side, and that is a separate question from where the equilibria are.

The non-zero equilibrium is usually the answer wanted, and it is the one that carries the model's meaning.

## Theorem (non-zero equilibria and their stability)

For $x'=rx(1-x/K)$ the equilibria are $0$ and $K$; the non-zero one is asymptotically stable because $f'(K)=-r<0$, and it is the carrying capacity reached from every $0<x_0<K$.

## Proof

Setting $f=0$ gives the two roots. Differentiating, $f'(x)=r(1-2x/K)$, so $f'(0)=r>0$ and $f'(K)=-r<0$. Linearisation then gives instability of $0$ and asymptotic stability of $K$; the explicit solution confirms monotone approach from below and above.

## Worked example

$r=0.5$, $K=4$, $x_0=1$.

**Step 1.** $x(t)=4/(1+3e^{-0.5t})$.

**Step 2.** At $t=2\ln3\approx2.197$, $e^{-0.5t}=1/3$, so $x=2$, halfway.

**Answer.** $x\to4$; the non-zero equilibrium is stable.

**Check.** $f'(4)=-0.5$, so perturbations decay at rate $0.5$, matching $3e^{-0.5t}\to0$.

### Common mistake

Calling every equilibrium with $f'<0$ globally attracting. That needs a trapping argument; in systems with several stable equilibria the basin matters, as in the bistable cubic $x'=x-x^3$.
