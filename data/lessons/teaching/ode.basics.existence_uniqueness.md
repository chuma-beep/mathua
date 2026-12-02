# Existence and Uniqueness of Solutions

An initial value problem asks for a solution that passes through a given point. The existence and uniqueness theorem gives conditions under which that solution is guaranteed to exist and to be the only one near the point.

## The existence and uniqueness theorem

Consider $y' = f(x,y)$ with $y(x_0) = y_0$. Suppose $f$ and $\partial f/\partial y$ are continuous on a rectangle containing $(x_0,y_0)$. Then there is an interval around $x_0$ on which a solution exists, and the solution is unique on that interval.

## Checking continuity

Check both functions at the initial point and on a small rectangle around it. For $y' = \sqrt{y-a}$ with $y_0 > a$, the right-hand side is continuous near the point. Its $y$-partial is $1/(2\sqrt{y-a})$, which is also continuous when $y > a$. If $y_0 = a$, the partial derivative is undefined, so the theorem gives no conclusion.

## When the theorem does not apply

Failure of the hypotheses does not prove that a solution fails to exist or that it is nonunique. It only means the theorem cannot decide the question. For $y' = \sqrt{y}$ with $y(0)=0$, the right-hand side is continuous but its $y$-partial is not continuous at the initial point. Solutions still exist, and uniqueness needs a separate argument.

## Theorem (Picard–Lindelöf)

Let $f(t,y)$ be continuous on a rectangle $R=|t-t_0|\le a$, $|y-y_0|\le b$ and Lipschitz in $y$ there, with constant $L$. Then the initial value problem $y'=f(t,y)$, $y(t_0)=y_0$ has exactly one solution on $|t-t_0|\le h$, where $h=\min(a,b/M)$ and $M=\max_R|f|$.

## Proof

Rewrite as $y(t)=y_0+\int_{t_0}^{t}f(s,y(s))\,ds$ and iterate $y_{k+1}=Ty_k$. On the space of continuous functions on $[t_0-h,t_0+h]$ the map $T$ is a contraction in the supremum norm with factor $Lh<1$ after choosing $h$ small enough, since $|Ty-Tz|\le Lh\,\|y-z\|$. Banach's fixed point theorem gives a unique fixed point, and any solution of the integral equation is a fixed point, so it is unique.

## Worked example

For $y'=y^2$, $y(0)=1$, separate: $-1/y=t+C$ gives $y=1/(1-t)$, which blows up at $t=1$, so the guaranteed interval is finite.

**Step 1.** On $|t|\le1/2$, $|y-1|\le1$, $M=4$, so $h=\min(1/2,1/4)=1/4$.

**Step 2.** The exact solution exists on $(-1,1)$, strictly larger than the guaranteed $1/4$: the theorem is sufficient, not sharp.

**Answer.** Unique local solution $y=1/(1-t)$ on $(-1,1)$; no global solution.

**Check.** $y'=1/(1-t)^2=y^2$ and $y(0)=1$.

### Common mistake

Replacing the Lipschitz hypothesis with continuity alone. For $y'=\sqrt{|y|}$, $y(0)=0$, both $y\equiv0$ and $y=t^2/4$ solve the problem, so uniqueness genuinely fails.
