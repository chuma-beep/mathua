# Anatomy of an optimization problem

An optimization problem names three things before it asks for anything: the quantity to be made small, the variables that may move, and the rules those variables must obey. Writing the three down separately is the whole skill, because most modelling errors are a variable that was never declared or a constraint that was silently dropped.

## Objective, variables and constraints

The objective is a single number computed from the variables, and the solver either minimizes or maximizes it. Variables carry a declared domain, real, non-negative, integer or binary, and that domain is a constraint in its own right. Constraints are equalities or inequalities that every accepted point must satisfy. A model is complete when each symbol in the objective appears in the variable list and each restriction in the sentence appears as a constraint.

## Classifying a model

Classification follows the shape of the objective and the constraints. A linear objective with linear constraints is a linear program. A quadratic objective with linear constraints is a quadratic program. Integer or binary variables make the model discrete. A model with a product of two variables, or a variable in a denominator, is nonlinear. The class decides which algorithm is legitimate, so the label is a claim about structure, not about difficulty.

## Writing an objective from a sentence

Translate the sentence in stages. Name the decision, assign a symbol and a unit. Write the quantity the sentence wants to reduce or increase as a sum of per-unit contributions. Then write each restriction as an inequality with a direction that matches the wording, at most, at least or exactly. Check the units of every term in the objective and in each constraint, because a mismatch there usually means a missing conversion factor rather than a wrong formula.

A model that states the objective, the variable domains and the constraints can be checked by someone else. A model that states only a formula cannot, because the reader has to guess which symbols were free and which rules were intended.

## Worked example

Minimise \(f(x,y)=x^2+y^2\) subject to \(x+y=4\) and \(x\ge 0\).

**Step 1. Name the parts.** The variables are \(x\) and \(y\), the objective is \(f\), and the constraints are the equality \(x+y=4\) and the bound \(x\ge 0\).

**Step 2. Remove the equality.** Set \(y=4-x\), so the objective becomes \(f(x)=x^2+(4-x)^2=2x^2-8x+16\) and the only remaining condition is \(x\ge 0\).

**Step 3. Solve the reduced problem.** \(f'(x)=4x-8=0\) gives \(x=2\), and \(y=2\).

**Answer.** The minimum is \(f(2,2)=8\).

**Check.** \(f(2,2)=4+4=8\), the constraint \(2+2=4\) holds, and \(f(x)=2(x-2)^2+8\) is a parabola with its vertex at \(x=2\), so no nearby point does better.

## Theorem

A continuous objective on a nonempty closed bounded feasible set attains its minimum. This is the extreme value theorem applied to the feasible set. It fails when the set is unbounded, as \(f(x)=e^{-x}\) on \(x\ge 0\) shows: the infimum \(0\) is never reached.

### Common mistake

Reading the objective as the thing being constrained. "Minimise cost subject to budget" fixes the budget as the constraint and the cost as the objective, and swapping them answers a different question.
