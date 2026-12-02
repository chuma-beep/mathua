# Homogeneous substitutions for first-order ODEs

A homogeneous first-order equation can be turned into a separable one by substituting y equals vx.

## Identify the substitution

Write the equation so that every term has the same total degree in x and y. The substitution y equals vx makes y prime equal v plus x v prime. This separates the dependence on x from the dependence on v.

## Transform the equation

Replace y and y prime in the original equation. Collect the v terms and divide by the factor that multiplies v prime. The result is a separable equation in v and x.

## Solve the separated equation

Integrate both sides after separating dv and dx. Substitute v equals y over x back into the solution. The initial condition then fixes the constant of integration.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (degree-zero right-hand sides reduce to separable)

If $y'=F(y/x)$ with $F$ continuous, then on any interval with $x\neq0$ the substitution $v=y/x$ gives the separable equation $xv'=F(v)-v$.

## Proof

Write $y=xv(x)$, so $y'=v+xv'$. Substituting into $y'=F(y/x)=F(v)$ gives $v+xv'=F(v)$, that is $xv'=F(v)-v$. Since $x\neq0$, this is $v'/(F(v)-v)=1/x$, separable; constant solutions arise where $F(v)=v$, corresponding to lines $y=vx$.

## Worked example

Solve $y'=(x+y)/x$ with $y(1)=2$.

**Step 1.** The right side is $1+y/x$, so $F(v)=1+v$ and $xv'=1$.

**Step 2.** Then $v'=1/x$, so $v=\ln|x|+C$.

**Step 3.** $y=x(\ln|x|+C)$ and $y(1)=2$ gives $C=2$.

**Answer.** $y=x(\ln|x|+2)$ on $(0,\infty)$.

**Check.** $y'=\ln x+3$ and $(x+y)/x=1+\ln x+2=\ln x+3$.

### Common mistake

Substituting $y=vx$ but then differentiating as if $v$ were constant, which silently drops the $xv'$ term and produces the wrong family.
