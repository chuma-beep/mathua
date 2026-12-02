# Classifying a second-order PDE

## The discriminant of a second-order equation

A second-order linear equation in two variables has coefficients on its three second derivatives, and the combination of the middle coefficient squared minus four times the product of the outer two is its discriminant. That number has the same form as the one from the quadratic formula, and it plays the same role.

The equation's type is decided by its sign and not by its size, so the value is worth computing before any solution method is chosen.

## The three types

A positive discriminant makes the equation hyperbolic, a zero one parabolic, and a negative one elliptic. Each type has its own character: hyperbolic equations have wave-like solutions that propagate, parabolic ones smooth initial data, and elliptic ones are determined by boundary values alone.

Recognising the type tells you which kind of data the problem needs and which method will work.

## Comparing with the classical equations

The wave equation has a positive discriminant, the heat equation a zero one, and Laplace's equation a negative one. The three classical equations are therefore one representative each of the three types, which is why they are the examples every course uses.

A general equation is classified by placing it beside those three, and the discriminant is how that placement is done.

## Theorem (classification of second-order equations)

For $Au_{xx}+2Bu_{xy}+Cu_{yy}+\text{lower order}=0$ the type is fixed by $\Delta=B^2-AC$: elliptic when $\Delta<0$, parabolic when $\Delta=0$, hyperbolic when $\Delta>0$. A change of variables with nonvanishing Jacobian multiplies $\Delta$ by the squared Jacobian determinant, so the sign is invariant.

## Proof

A linear change of variables transforms $(A,B,C)$ by congruence, so the matrix $\begin{pmatrix}A&B\\B&C\end{pmatrix}$ changes by $J^{\mathsf T}MJ$, whose determinant is $\det(J)^2(AC-B^2)$. The determinant is therefore multiplied by a positive factor, so its sign, that is the sign of $-\Delta$, is preserved. Canonical forms are $u_{\xi\xi}+u_{\eta\eta}$ (elliptic), $u_{\xi\xi}$ (parabolic) and $u_{\xi\eta}$ (hyperbolic).

## Worked example

Classify $u_{xx}+2u_{xy}+u_{yy}=0$ and solve it.

**Step 1.** $A=1$, $B=1$, $C=1$, so $\Delta=1-1=0$: parabolic.

**Step 2.** Factor the symbol: $(\partial_x+\partial_y)^2u=0$, so $v=u_x+u_y$ solves the transport equation $v_x+v_y=0$.

**Step 3.** Hence $v=f(y-x)$ and integrating along characteristics gives $u=f(y-x)+xg(y-x)$.

**Answer.** Parabolic; general solution $u=f(y-x)+xg(y-x)$.

**Check.** With $w=y-x$, $u_x=-f'-xg'-g$, $u_{xx}=f''+xg''+2g'$, $u_{xy}=-f''-xg''-g'$, $u_{yy}=f''+xg''$; the combination $u_{xx}+2u_{xy}+u_{yy}=0$.

### Common mistake

Reading the mixed coefficient as $B$ when the equation is written with $2B$. Using $B=2$ here would wrongly give $\Delta=4-1=3$, i.e. hyperbolic.
