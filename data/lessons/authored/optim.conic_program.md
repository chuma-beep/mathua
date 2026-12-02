# Conic programs

A conic program minimises a linear function over the intersection of an affine set and a convex cone. Linear, quadratic and semidefinite programs are conic programs.

## The standard form

The primal minimises c transposed x subject to Ax equal to b and x in a closed convex cone. The cone replaces the nonnegative orthant of linear programming.

## The dual cone

The dual cone holds the vectors with nonnegative inner product against every cone member. The dual program maximises b transposed y subject to a transposed y plus a slack in the dual cone.

## Self-dual cones

The nonnegative orthant, the second-order cone and the semidefinite cone are self-dual. Self-duality makes the primal and dual forms look alike, which is what interior-point methods exploit.

To check your understanding, write the conic constraint, write the dual objective and recognise a self-dual cone.

A conic program is a linear program whose variables live in a cone rather than an orthant.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Worked example

Write "minimise \(x+y\) subject to \(x+y=1\), \(x,y\ge0\)" as a conic program.

**Step 1. Name the cone.** The nonnegative orthant \(\mathbb{R}^2_+\) is a cone, so the condition \(x,y\ge0\) is membership of \(\mathbb{R}^2_+\).

**Step 2. Name the affine set.** The equality \(x+y=1\) defines an affine set.

**Step 3. State the program.** Minimise \(c^\top z\) with \(c=(1,1)\) over \(z\in(\{x+y=1\})\cap\mathbb{R}^2_+\).

**Answer.** The optimum is \(1\), attained at any feasible point because the objective is constant on the affine set.

**Check.** Any point \((t,1-t)\) with \(t\in[0,1]\) gives value \(1\), so the optimal set is a segment, and that is the translation of the nonnegative orthant.

## Theorem

A conic program minimises a linear function over the intersection of an affine set and a closed convex cone. Linear, second-order cone and semidefinite programs are the three standard cases, and each has a dual formed from the dual cone.

### Common mistake

Assuming every convex problem is conic. A nonlinear convex objective is not linear in the variables, and it needs a lift, such as the epigraph variable in a second-order cone reformulation.
