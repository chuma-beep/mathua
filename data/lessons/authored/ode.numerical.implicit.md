# Implicit Euler and stiff equations

Implicit Euler uses the slope at the next point. It is more stable than explicit Euler on stiff equations.

## Apply the implicit step

The update is y next equals y plus h f of t plus h and y next. The unknown appears on both sides. This implicit equation must be solved at every step.

## Solve the implicit equation

For a linear equation the solve is a division by 1 minus h times the coefficient. For a nonlinear equation a Newton iteration is typical. The extra work per step buys stability.

## Test stiffness

A stiff equation has a fast decaying mode and a slow mode. Explicit Euler needs a very small step for stability. Implicit Euler can take a much larger step and still remain bounded.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (implicit Euler is A-stable but first order)

Backward Euler $y_{n+1}=y_n+hf(t_{n+1},y_{n+1})$ has local error $O(h^2)$ and global error $O(h)$, and on $y'=\lambda y$ its amplification factor is $1/(1-h\lambda)$, which has modulus below 1 for every $h\lambda$ with $\operatorname{Re}\lambda<0$: the method is A-stable.

## Proof

Expanding $y(t_n)$ about $t_{n+1}$ gives $y(t_n)=y(t_{n+1})-hy'(t_{n+1})+O(h^2)$, so the defect is $\tfrac{h^2}{2}y''$, the same magnitude as forward Euler but of opposite sign. For the test equation $y_{n+1}(1-h\lambda)=y_n$, giving the stated factor; when $\operatorname{Re}\lambda<0$ the denominator has modulus at least 1, so the factor is at most 1 for every $h$, with equality only in the limit.

## Worked example

$y'=-10y$, $y(0)=1$, $h=0.5$, one step.

**Step 1.** $y_1=y_0/(1+5)=1/6=0.16667$.

**Step 2.** The exact value is $e^{-5}=0.00674$.

**Answer.** $y_1=0.16667$; the step is stable but grossly inaccurate because $h$ is far too large for accuracy.

**Check.** The amplification factor $1/6$ lies in $(0,1)$, so no blow-up occurs, in contrast with forward Euler's factor $-4$.

### Common mistake

Equating stability with accuracy. A-stability only bounds the growth of errors; it says nothing about their size, and with $h\lambda$ of size 5 the answer can be wrong by a factor of 25.
