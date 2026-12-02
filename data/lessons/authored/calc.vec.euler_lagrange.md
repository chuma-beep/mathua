# The Euler-Lagrange equation

The Euler-Lagrange equation is the stationary condition for a functional. It turns an optimisation over curves into a differential equation.

## Functional derivative

The first variation of an integral with Lagrangian L produces the Euler-Lagrange equation. For L equal to half y prime squared plus a y, the equation is y double prime equals a. The coefficient a is the derivative of the potential term.

## Solving the equation

For a constant right-hand side, integrate twice. The initial conditions determine the two constants. A zero slope and zero value at the origin give a pure quadratic.

## Straight-line check

For L equal to half y prime squared, the Euler-Lagrange equation is y double prime equals zero. Every straight line solves it. The straight line is the shortest path in the plane.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the Euler-Lagrange equation)

Let $L(x,y,p)$ be $C^2$ on a region and let $J[y]=\int_a^b L(x,y,y')\,dx$ with $y(a)=A$, $y(b)=B$ fixed. If $y$ is $C^2$ and minimises $J$ among such curves, then

$$\frac{d}{dx}\frac{\partial L}{\partial y'}=\frac{\partial L}{\partial y}$$

at every $x\in(a,b)$.

## Proof

Take any $h\in C^2$ with $h(a)=h(b)=0$ and set $\Phi(\varepsilon)=J[y+\varepsilon h]$. Since $y$ minimises, $\Phi'(0)=0$. Differentiating under the integral,

$$\Phi'(0)=\int_a^b\left(\frac{\partial L}{\partial y}h+\frac{\partial L}{\partial y'}h'\right)dx .$$

Integrate the second term by parts; the boundary term vanishes because $h$ vanishes at both ends:

$$\Phi'(0)=\int_a^b\left(\frac{\partial L}{\partial y}-\frac{d}{dx}\frac{\partial L}{\partial y'}\right)h\,dx .$$

The bracket is continuous and its integral against every such $h$ is zero, so by the fundamental lemma of the calculus of variations it is identically zero.

## Worked example

Minimise $J[y]=\int_0^2\left(y'^2+y\right)dx$ with $y(0)=0$ and $y(2)=1$.

**Step 1.** Here $L=y'^2+y$, so $\partial L/\partial y'=2y'$ and $\partial L/\partial y=1$.

**Step 2.** The Euler-Lagrange equation reads $\frac{d}{dx}(2y')=1$, that is $2y''=1$.

**Step 3.** Integrate twice: $y'=\tfrac{x}{2}+C$ and $y=\tfrac{x^2}{4}+Cx+D$.

**Step 4.** Impose $y(0)=0$, giving $D=0$, and $y(2)=1$, giving $1+2C=1$, so $C=0$.

**Answer.** $y(x)=x^2/4$.

**Check.** $y'=x/2$, so $\frac{d}{dx}(2y')=1$ equals $\partial L/\partial y=1$ identically, and both endpoint values hold.

### Common mistake

Forgetting that $L$ may depend on $x$ explicitly. When it does, the correct equation still has the total derivative $\frac{d}{dx}$, not the partial one; using $\partial/\partial x$ of $\partial L/\partial y'$ silently drops the terms through $y$ and $y'$.
