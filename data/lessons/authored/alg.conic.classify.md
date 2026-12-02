# Classifying a conic

A conic section is a circle, an ellipse, a parabola or a hyperbola. Its equation, before any rotation, can be classified by looking at which variables are squared and how their coefficients compare.

## Count the squared terms

A parabola has exactly one squared variable. An equation such as \(y=ax^2+bx+c\) is a parabola because \(y\) is not squared.

The other three conics have both \(x^2\) and \(y^2\). That single observation separates the parabola from the rest before any coefficient is read.

## Compare the coefficients

When both variables are squared with the same sign, the coefficients decide between a circle and an ellipse. Equal coefficients give a circle; unequal coefficients give an ellipse.

An equation such as \(x^2+y^2=25\) has equal coefficients of one, so it is a circle. Writing the same circle as \(\frac{x^2}{25}+\frac{y^2}{25}=1\) keeps the coefficients equal, and it is still a circle, not an ellipse.

## Check the signs

Opposite signs between the squared terms give a hyperbola. The equation \(\frac{x^2}{9}-\frac{y^2}{4}=1\) has a plus for \(x^2\) and a minus for \(y^2\), so it is a hyperbola.

The four cases are therefore:

- one squared variable: parabola;
- two squared variables, equal coefficients: circle;
- two squared variables, unequal coefficients, same sign: ellipse;
- two squared variables, opposite signs: hyperbola.

Read the equation in that order. The classification does not require completing the square or finding a center.

## Theorem (classifying a conic from its equation)

For $Ax^2+Bxy+Cy^2+Dx+Ey+F=0$, the discriminant $\Delta=B^2-4AC$ determines the type: $\Delta<0$ gives an ellipse (or circle when $A=C$ and $B=0$), $\Delta=0$ a parabola, and $\Delta>0$ a hyperbola, with degenerate cases when the equation factors.

## Proof

The quadratic part $Ax^2+Bxy+Cy^2$ is the restriction of a quadratic form whose matrix has determinant $AC-B^2/4$, so its sign pattern is fixed by $\Delta$. Rotating coordinates diagonalises that form, turning the equation into $\lambda_1u^2+\lambda_2v^2+$linear$+F=0$; both $\lambda$ of the same sign give an ellipse, one zero a parabola, and opposite signs a hyperbola. The linear terms only translate the centre.

## Worked example

Classify $4x^2+9y^2-16x+18y-11=0$.

**Step 1.** $A=4$, $B=0$, $C=9$, so $\Delta=-144<0$: ellipse.

**Step 2.** Complete squares: $4(x-2)^2+9(y+1)^2=11+16+9=36$.

**Step 3.** Divide: $\frac{(x-2)^2}{9}+\frac{(y+1)^2}{4}=1$.

**Answer.** An ellipse centred at $(2,-1)$ with semi-axes 3 and 2.

**Check.** Setting $y=-1$ gives $x-2=\pm3$, and setting $x=2$ gives $y+1=\pm2$, matching the axes.

### Common mistake

Using $B^2-4AC$ with $B$ taken as the full cross coefficient when the equation is written with $2Bxy$; then the discriminant is $4(B^2-AC)$.
