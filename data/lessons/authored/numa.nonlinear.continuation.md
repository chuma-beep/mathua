# Continuation methods

Continuation tracks a solution as a parameter varies, using each solution as the starting point for the next. It turns a hard global problem into a sequence of easy local ones.

## Prediction and correction

A tangent predictor estimates the next point and Newton correction restores the constraint. Adaptive step control shrinks the step near folds.

## Parameter stepping

With step h over a parameter interval of length L, at least L/h steps are needed. Each step costs one or two linear solves.

## Folds

At a turning point the solution branch bends back, so the parameter cannot serve as the continuation variable. Arc-length continuation parametrises by distance along the curve instead.

To check your understanding, take a tangent predictor, count the steps and recognise a turning point.

Continuation starts from a solution that is known and walks to one that is not.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (continuation follows a path of solutions)

To solve $F(x)=0$ from a known solution of $F_0(x)=0$, embed both in $H(x,\lambda)=(1-\lambda)F_0(x)+\lambda F(x)$ and follow the curve $H=0$ from $\lambda=0$ to $\lambda=1$ by a predictor step $\dot x=-H_x^{-1}H_\lambda$ and a Newton corrector.

## Proof

Differentiating $H(x(\lambda),\lambda)=0$ gives $H_x\dot x+H_\lambda=0$, so the tangent is $\dot x=-H_x^{-1}H_\lambda$ wherever $H_x$ is nonsingular. Stepping along that tangent and then solving $H=0$ at the new $\lambda$ by Newton keeps the iterate on the curve; the path is locally a graph over $\lambda$ exactly where the Jacobian stays nonsingular, and a fold occurs where it does not.

## Worked example

**Step 1.** Solve $x^2-\lambda=0$ from $\lambda=1$, $x=1$, to $\lambda=2$.
**Step 2.** Tangent $\dot x=1/(2x)=0.5$; a predictor step of $0.1$ in $\lambda$ gives $x=1.05$.
**Step 3.** One Newton correction: $x\leftarrow x-(x^2-1.1)/(2x)=1.05-0.0025/2.1=1.04881$.

**Answer.** $x=1.04881$ at $\lambda=1.1$.

**Check.** $\sqrt{1.1}=1.04881$, so the corrector recovered the exact branch point.

### Common mistake

taking steps too large near a fold, where the tangent becomes infinite and the parameter $\lambda$ must be replaced by arclength.
