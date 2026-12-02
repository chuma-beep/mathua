# Riccati equations

A Riccati equation is first-order and quadratic in the unknown. One particular solution converts it into a linear equation.

## Identify a particular solution

Substitute a simple trial such as a constant into the Riccati equation. A constant works when the coefficient functions cancel at that value. The particular solution does not need to satisfy the initial condition.

## Apply the Riccati substitution

Set y equal to the particular solution plus one over u. Differentiate and substitute into the Riccati equation. The quadratic terms cancel and leave a linear equation for u.

## Solve the resulting linear equation

Solve the linear equation for u with an integrating factor. Invert u to recover y. The constant is fixed by the original initial condition, not by the particular solution.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (a known solution linearises Riccati)

If $y_1$ solves $y'=q_0+q_1y+q_2y^2$ with $q_2\neq0$, then $y=y_1+1/v$ solves the same equation exactly when $v$ solves the linear equation
$$v'=-(q_1+2q_2y_1)v-q_2 .$$

## Proof

Substitute $y=y_1+1/v$: $y'=y_1'-v'/v^2$ and $q_0+q_1y+q_2y^2=q_0+q_1y_1+q_2y_1^2+\frac{q_1+2q_2y_1}{v}+\frac{q_2}{v^2}$. Using $y_1'=q_0+q_1y_1+q_2y_1^2$ and cancelling, $-v'/v^2=\frac{q_1+2q_2y_1}{v}+\frac{q_2}{v^2}$, which is the stated linear equation after multiplying by $-v^2$.

## Worked example

Solve $y'=y^2-\frac{2}{x^2}$ knowing that $y_1=1/x$ is a solution.

**Step 1.** Here $q_0=-2/x^2$, $q_1=0$, $q_2=1$, so $v'=-\frac{2}{x}v-1$.

**Step 2.** With $\mu=x^2$, $(x^2v)'=-x^2$, so $x^2v=-\frac{x^3}{3}+C$.

**Step 3.** Thus $v=Cx^{-2}-\frac{x}{3}$ and $y=\frac1x+\frac{1}{Cx^{-2}-x/3}$.

**Step 4.** Take $C=1$: at $x=1$, $y=1+\frac{1}{1-1/3}=2.5$.

**Answer.** $y=\frac1x+\Bigl(x^{-2}-\frac{x}{3}\Bigr)^{-1}$.

**Check.** At $x=1$ the right side $y^2-2/x^2=6.25-2=4.25$; differentiating the answer gives $-1+2.333/0.4444=4.25$.

### Common mistake

Substituting $y=y_1+v$ instead of $y=y_1+1/v$. Only the reciprocal substitution cancels the quadratic term and leaves a linear equation.
