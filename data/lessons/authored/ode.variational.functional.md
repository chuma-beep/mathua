# Functionals and variations

A functional assigns a number to a whole curve, and a variation is a one-parameter family of curves through a candidate. The first variation is the derivative of the functional at that candidate, and stationarity is the condition for an extremal.

## The functional

The functional integrates a Lagrangian that depends on position, slope and the independent variable. Changing the curve changes the integral, so the functional is a function of a function rather than of a number.

## The variation

A variation adds a small multiple of an admissible perturbation to the candidate. The perturbation vanishes at the endpoints, which keeps the comparison inside the class of curves with the prescribed boundary values.

## Stationarity

The derivative of the functional with respect to the variation parameter must vanish at zero for every admissible perturbation. That condition is what produces the Euler-Lagrange equation in the next concept.

To check your understanding, write the integral, choose an admissible perturbation and differentiate with respect to the parameter.

A functional is the object that makes the calculus of variations a calculus, and the variation is its derivative.

## Theorem (stationarity of a functional)

Let $J[y]=\int_a^bL(x,y,y')\,dx$ with $L$ $C^2$ and let $y$ be $C^2$ with fixed endpoints. Then $y$ is stationary, meaning $\frac{d}{d\varepsilon}J[y+\varepsilon h]\big|_{\varepsilon=0}=0$ for every admissible $h$, if and only if $y$ solves the Euler–Lagrange equation; and a minimiser is necessarily stationary.

## Proof

The derivative is $\int_a^b(L_yh+L_{y'}h')dx$; integrating by parts as in the Euler–Lagrange derivation gives $\int_a^b(L_y-\tfrac{d}{dx}L_{y'})h\,dx$. If $y$ is stationary this vanishes for all $h$, hence the bracket is zero by the fundamental lemma. Conversely if the bracket vanishes the integral does. A minimiser has $J[y+\varepsilon h]\ge J[y]$ near $\varepsilon=0$, so the one-sided derivatives have the signs that force the two-sided derivative to vanish.

## Worked example

Compare $y=x$ with the stationary function for $J[y]=\int_0^1(y^2+y'^2)dx$, $y(0)=0$, $y(1)=1$.

**Step 1.** The equation $2y-2y''=0$ gives $y''=y$, so $y=Ae^{x}+Be^{-x}$.

**Step 2.** The data force $A+B=0$ and $Ae+Be^{-1}=1$, so $A=\dfrac{1}{e-e^{-1}}=\dfrac{1}{2\sinh1}=0.42546$.

**Step 3.** $J[x]=\int_0^1(x^2+1)dx=\tfrac13+1=1.3333$.

**Step 4.** For the stationary $y$, $J=\bigl[yy'\bigr]_0^1=\ y'(1)=2A\cosh1=1.3130$.

**Answer.** The stationary function gives $1.3130<1.3333$: the straight line is admissible but not optimal.

**Check.** Both functions satisfy the boundary conditions, and the stationary value is smaller, as a minimum must be.

### Common mistake

Assuming the straight line is always the minimiser. It is optimal only when $L$ does not depend on $y$; here the $y^2$ term pulls the graph upward.
