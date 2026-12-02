# Laplace transform of derivatives

The Laplace transform turns a derivative into multiplication by s minus an initial value. This is what converts an initial-value problem into algebra.

## Transform a derivative

The transform of y prime is s times the transform of y minus y at zero. For a second derivative, multiply by s squared and subtract s y at zero and y prime at zero. Each derivative adds one factor of s and one initial condition.

## Insert the initial condition

Substitute the given value of y at zero into the transform formula. The transformed equation is then an algebraic equation in the transform of y. No derivative remains.

## Solve the transformed equation

Collect the transform of y on one side. Divide by the polynomial in s that multiplies it. The inverse Laplace transform of the result is the solution in time.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (solving an initial value problem by transform)

Applying $\mathcal L$ to $y''+ay'+by=g$ turns it into
$$(s^2+as+b)Y(s)=\tilde g(s)+(s+a)y(0)+y'(0),$$
an algebraic equation; $Y$ is then inverted to give $y$. Uniqueness follows from Lerch's theorem.

## Proof

Use the derivative rule twice: $\mathcal L\{y''\}=s^2Y-sy(0)-y'(0)$ and $\mathcal L\{y'\}=sY-y(0)$. Substituting and collecting terms gives the displayed equation, whose right side is known once the data are fixed. Since the transform is injective on continuous functions, the solution recovered is the only one.

## Worked example

Solve $y''+y=0$, $y(0)=1$, $y'(0)=0$.

**Step 1.** $(s^2+1)Y=s\cdot1+0$, so $Y=\frac{s}{s^2+1}$.

**Step 2.** $\mathcal L^{-1}\{\frac{s}{s^2+1}\}=\cos t$.

**Answer.** $y=\cos t$.

**Check.** $y''=-cos t$, so $y''+y=0$; $y(0)=1$ and $y'(0)=-\sin0=0$.

### Common mistake

Dropping the initial terms when transforming $y'$ and $y''$. They are the entire reason the method solves initial value problems rather than just the homogeneous equation.
