# Solving Systems by Substitution

Substitution solves a system by turning two equations in two unknowns into one
equation in one unknown: isolate a variable in one equation, then substitute
that expression wherever the variable appears in the other equation. Use it
when one equation already isolates a variable or isolates one cheaply.

## Isolate one variable

Pick the equation where a variable stands almost alone: a lone \(x\), a lone
\(y\), or anything with coefficient 1 or -1. Solve that equation for
the variable, keeping the expression exact. For \(x + 2y = 7\), isolating
\(x\) gives \(x = 7 - 2y\). Do not round or approximate; the expression must
stay exact to feed the next step.

## Substitute and solve

Replace every occurrence of the isolated variable in the *other* equation with
the expression, then solve the resulting one-variable equation. With
\(x = 7 - 2y\) and \(3x - y = 7\): \(3(7 - 2y) - y = 7\), so \(21 - 7y = 7\)
and \(y = 2\). Back-substitute to recover the other variable:
\(x = 7 - 2(2) = 3\). A \(2 \times 2\) system collapses to one linear
equation, which always solves the same way.

## Check in both equations

A pair solves the system only if it satisfies *every* equation, checking one
is not enough. For \((3, 2)\): \(3 + 2(2) = 7\) and \(3(3) - 2 = 7\), so the
pair checks out in both. If a check fails, the substitution or the arithmetic
slipped; rework the same steps rather than starting over.

## Theorem (the substitution method)

If one equation gives a variable explicitly, substituting that expression into the other equation reduces the system to one equation in one unknown; each solution of the reduced equation yields one solution of the system.

## Proof

On the solution set the two equations hold simultaneously, so replacing the variable by its equal expression preserves the truth of the second equation. Conversely, any value satisfying the reduced equation, together with the value given by the first equation, satisfies both, because the first equation is met by construction.

## Worked example

Solve $y=2x-1$ and $3x+2y=12$.

**Step 1.** Substitute: $3x+2(2x-1)=12$.

**Step 2.** Expand: $7x-2=12$, so $x=2$.

**Step 3.** Then $y=3$.

**Answer.** $(2,3)$.

**Check.** $3(2)+2(3)=12$, and $y=4-1=3$.

### Common mistake

Substituting into the same equation that supplied the expression, which produces an identity and no information.
