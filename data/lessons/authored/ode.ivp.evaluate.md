# Solving an initial value problem

## One constant per integration

Integrating a first-order equation introduces one constant, and the general solution carries it. The initial condition is what fixes it: substituting the given point into the general solution leaves one equation in one unknown.

So an initial value problem is an integration followed by a substitution, and the order of those two steps matters.

## Using the initial condition

The condition is usually given at zero, which makes the substitution immediate, but any point works the same way. Solving for the constant is the step to show, because it is where the answer stops being a family.

A solution with a constant still in it has not answered the question the initial value asked.

## Evaluating at a point

Once the constant is known the solution is a function, and a question can ask for its value anywhere. Evaluating is then arithmetic, and it is worth doing last, after the constant is fixed, rather than substituting both points into the general form.

The check is the initial condition itself: the finished solution must give the given value at the given point.

## Theorem (the solution of an initial value problem is a function of the data)

If $f$ is continuous and Lipschitz in $y$ near $(t_0,y_0)$, the IVP $y'=f(t,y)$, $y(t_0)=y_0$ has a unique solution, and that solution depends continuously on $(t_0,y_0)$: a change of size $\delta$ in the data changes the solution by at most $\delta e^{L|t-t_0|}$.

## Proof

Uniqueness is Picard–Lindelöf. For continuous dependence, let $y$ and $z$ solve the problem with data $(t_0,y_0)$ and $(t_0,z_0)$. Then $|y(t)-z(t)|\le|y_0-z_0|+\int_{t_0}^{t}L|y-z|\,ds$, and Gronwall's inequality gives the stated bound.

## Worked example

Evaluate the solution of $y'=y$, $y(0)=2$ at $t=1$.

**Step 1.** Separating, $y=Ce^{t}$ with $C=2$.

**Step 2.** $y(1)=2e=5.43656$.

**Step 3.** A data change to $y(0)=2.01$ gives $5.46375$, a change of $0.0272=0.01e$, exactly the predicted factor $e^{L}=e$ for $L=1$.

**Answer.** $y(1)=5.43656$.

**Check.** $y'=2e^t=y$ and $y(0)=2$.

### Common mistake

Reporting a numeric value without stating the interval of validity. Here the solution is global, but $y'=y^2$, $y(0)=2$, lives only on $t<1/2$.
