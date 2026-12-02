# Matched asymptotic expansions

Matched asymptotics builds one approximation from an outer solution and an inner solution by requiring their overlapping limits to agree. The matching condition fixes the constants that the two expansions leave free.

## Outer and inner

The outer expansion uses the original variable and is valid away from the layer. The inner expansion uses the stretched variable and is valid inside it, and each carries its own free constants.

## The matching condition

The outer solution expanded near the boundary must equal the inner solution expanded far from it. The equality holds order by order in the parameter and determines the constants.

## Composite expansion

Adding the two expansions and subtracting their common limit produces one expression valid across the whole domain. The subtraction avoids counting the overlap twice.

To check your understanding, write the outer expansion, expand the outer solution near the layer and add the two expansions.

Matching is the step that turns two local descriptions into a single uniformly valid approximation.

## Theorem (matching inner and outer expansions)

For $\varepsilon y''+y'=1$ on $[0,1]$ with $y(0)=y(1)=0$, the outer solution is $y_o=x-1$, the inner solution near $x=0$ is $y_i=-1+e^{-x/\varepsilon}$, and they match because $y_i\to-1=y_o(0)$. The difference between the exact solution and $x-1+e^{-x/\varepsilon}$ is $O(\varepsilon)$ uniformly.

## Proof

The outer expansion drops $\varepsilon y''$: $y_o'=1$, so $y_o=x+A$ and the condition $y(1)=0$ gives $A=-1$, that is $y_o=x-1$. In the inner variable $\tau=x/\varepsilon$ the equation becomes $y_{\tau\tau}+y_\tau=\varepsilon$, whose general solution is $y=\varepsilon\tau+B+Ce^{-\tau}$; the condition $y(0)=0$ gives $B+C=0$, and matching $\lim_{\tau\to\infty}(y-\varepsilon\tau)=B$ to $y_o(0)=-1$ gives $B=-1$, $C=1$. The difference between the exact solution and $x-1+e^{-x/\varepsilon}$ solves the homogeneous problem with $O(\varepsilon)$ data at $x=1$, hence is $O(\varepsilon)$.

## Worked example

Take $\varepsilon=0.1$, evaluate at $x=0.1$.

**Step 1.** Exact solution: $y=x-1+e^{-x/\varepsilon}$.

**Step 2.** $e^{-1}=0.36788$, so $y=0.1-1+0.36788=-0.53212$.

**Step 3.** The outer value at that point is $x-1=-0.9$; the layer contributes $0.36788$, so neglecting it is a $40\%$ error.

**Answer.** $y(0.1)=-0.53212$ with $\varepsilon=0.1$.

**Check.** $y'=1-\frac1\varepsilon e^{-x/\varepsilon}$ and $y''=\frac{1}{\varepsilon^2}e^{-x/\varepsilon}$, so $\varepsilon y''+y'=\frac1\varepsilon e^{-x/\varepsilon}+1-\frac1\varepsilon e^{-x/\varepsilon}=1$, and $y(0)=0$, $y(1)\approx0$.

### Common mistake

Forgetting that the layer satisfies the full equation including the small parameter in the boundary condition, and matching on values instead of on matched limits.
