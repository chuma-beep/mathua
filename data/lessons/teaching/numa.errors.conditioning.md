# The Condition Number of a Problem

**Condition number:** the factor by which a small relative change in the data can be magnified into a relative change in the answer, a property of the problem rather than of any algorithm.

## Sensitivity of the answer

A problem is well conditioned when a small relative perturbation of its data changes the answer only a little, and ill conditioned when it can change the answer a lot. The condition number makes this quantitative. It depends on the problem alone, so no clever algorithm can remove it; a good algorithm can only avoid adding error on top.

## Worked: raising to a power

For the function that raises its argument to the power n, the relative condition number is the size of x times the derivative divided by the size of the function. The x cancels, leaving n. Squaring is therefore well conditioned near a value of order one, while raising to the twentieth power multiplies any relative error in the input by twenty.

## Conditioning is not stability

An ill-conditioned problem has sensitive answers even when solved exactly, while an unstable algorithm adds avoidable error to a problem that may be perfectly conditioned. The two ideas combine multiplicatively: the computed relative error is roughly the condition number times the backward error of the algorithm. Separating them tells you whether to change the problem or the method.

## Theorem (the condition number of a function evaluation)

For a differentiable $f$ with $f(x)\neq0$, the relative condition number of computing $f(x)$ is $\kappa(x)=\left|\dfrac{xf'(x)}{f(x)}\right|$; the computed relative error is about $\kappa$ times the relative error in $x$.

## Proof

A perturbation $x+\delta x$ changes $f$ by $f'(x)\delta x$ to first order. Dividing by $f(x)$ gives the relative change $|f'(x)\delta x/f(x)|$, and factoring out the relative change $|\delta x/x|$ leaves $\kappa$. This is the operator norm of the linearisation in relative coordinates.

## Worked example

Evaluate $f(x)=\sqrt x$ at $x=4$ with $x$ known to relative accuracy $10^{-10}$.
**Step 1.** $f'(x)=1/(2\sqrt x)$, so $\kappa=|x\cdot1/(2\sqrt x)/\sqrt x|=1/2$.
**Step 2.** The relative error in the result is therefore at most $5\times10^{-11}$.
**Step 3.** An absolute perturbation of $10^{-9}$ in $x$ gives $\sqrt{4.000000001}=2.00000000025$, a relative change of $1.25\times10^{-10}$, consistent.

**Answer.** $\kappa=1/2$, so evaluation halves the relative error.

**Check.** $\sqrt{4}(1+5\times10^{-11})=2+1\times10^{-10}$ matches the computed value.

### Common mistake

Assuming condition number one: for $f(x)=\tan x$ near $\pi/2$ the condition number is huge and the evaluation is genuinely ill-conditioned.
