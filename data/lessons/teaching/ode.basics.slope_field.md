# Slope Fields and Solution Curves

A first-order differential equation can be read as a direction field. At every point where the right-hand side is defined, the equation gives the slope of the solution curve that passes through that point.

## Reading a slope field

For an equation written as $y' = f(x,y)$, evaluate $f$ at a point $(x_0,y_0)$. The number $f(x_0,y_0)$ is the slope of the short segment drawn at that point. A solution curve follows those segments, so a slope field lets us predict the shape of a solution before solving the equation. For example, $y' = x + y$ has slope 5 at $(2,3)$, because $2 + 3 = 5$.

## Equilibrium solutions

An equilibrium solution is constant. If $y = c$ is constant, then $y' = 0$, so every equilibrium value must satisfy $f(x,c) = 0$ for the relevant range of $x$. For the autonomous equation $y' = y(4-y)$, the equilibria are $y = 0$ and $y = 4$. Between them the slope is positive, and outside them it is negative, so the field shows solutions moving away from 0 and toward 4.

## Concavity from the differential equation

Differentiate $y' = f(x,y)$ with respect to $x$:

$$y'' = f_x(x,y) + f_y(x,y)y' = f_x(x,y) + f_y(x,y)f(x,y).$$

The sign of $y''$ tells us whether a solution curve is concave up or concave down. At $(2,3)$ for $y' = x + y$, we get $f_x = 1$ and $f_y = 1$, so $y'' = 1 + 5 = 6$. The solution curve is concave up there.

## Theorem (the direction field and its isoclines)

For $y'=f(t,y)$ the slope field assigns slope $f(t,y)$ at each point, so every solution is tangent to the field. The isocline of slope $m$ is the curve $f(t,y)=m$; in particular $f=0$ marks horizontal tangents.

## Proof

A solution satisfies $y'(t)=f(t,y(t))$ at every point, which is precisely the statement that its tangent at $(t,y(t))$ has the prescribed slope. Curves of constant slope are level sets of $f$, and where $f$ changes sign across such a level set the solution has a local extremum there.

## Worked example

Sketch $y'=x-y$.

**Step 1.** Slope zero on $y=x$, positive below it (since $x-y>0$) and negative above.

**Step 2.** Slope $-1$ on $y=x+1$ and $+1$ on $y=x-1$, so the field shears upward as $x$ grows.

**Step 3.** The solution through the origin is $y=x-1+e^{-x}$, which approaches $y=x-1$ from above.

**Answer.** Solutions are captured by the line $y=x-1$; the field points up below $y=x$ and down above it.

**Check.** $y'=1-e^{-x}$ and $x-y=x-(x-1+e^{-x})=1-e^{-x}$, equal as required.

### Common mistake

Treating isoclines as solution curves. They are loci of equal slope; only the special isocline $f=0$ coincides with a solution when it is also an equilibrium level.
