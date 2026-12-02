# Homogeneous linear recurrences

A homogeneous linear recurrence expresses each term as a fixed linear combination of earlier terms with no forcing term. Its solutions form a vector space spanned by characteristic-root sequences.

## The form

\(a_n=c_1a_{n-1}+\cdots+c_da_{n-d}\) with constant coefficients. The order is \(d\), and \(d\) initial values determine the sequence.

## The characteristic equation

Substituting \(a_n=r^n\) gives \(r^d=c_1r^{d-1}+\cdots+c_d\). Its roots generate the solution space.

## Superposition

Linear combinations of solutions are solutions. That is why a basis of \(d\) independent sequences describes every solution once the initial values are fixed.

To check your understanding, identify the order, substitute r^n and combine two solutions.

Homogeneous recurrences are linear algebra in sequence form. The characteristic roots replace the matrix in the finite-dimensional case.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the solution space of a homogeneous recurrence)

For a homogeneous linear recurrence of order $d$ with constant coefficients, the set of solutions is a vector space of dimension $d$: every solution is a linear combination of $d$ basic solutions, and one may choose $r_1^n, \dots, r_d^n$ when the characteristic roots are distinct.

## Proof

The map from a solution to its first $d$ values $(a_0, \dots, a_{d-1})$ is linear and injective, because the recurrence determines every later term from those $d$ values. It is surjective: any prescribed $d$-tuple generates a sequence by the recurrence. So the solution space is isomorphic to $\mathbb{R}^d$ and has dimension $d$. When the roots are distinct, the $d$ sequences $r_i^n$ are linearly independent: a nontrivial linear combination vanishing for all $n$ would give a polynomial in $n$ with $d$ distinct roots after multiplying by $r_1^{-n}$, which forces all coefficients to vanish. They therefore form a basis.

## Worked example

Solve $a_n = 5a_{n-1} - 6a_{n-2}$ with $a_0 = 1$, $a_1 = 2$.

**Step 1.** Characteristic polynomial $r^2 - 5r + 6 = (r-2)(r-3)$, roots $2$ and $3$.

**Step 2.** General solution $a_n = A\cdot 2^n + B\cdot 3^n$.

**Step 3.** Initial conditions: $A + B = 1$ and $2A + 3B = 2$.

**Step 4.** Subtract twice the first from the second: $B = 0$, so $A = 1$.

**Answer.** $a_n = 2^n$.

**Check.** $a_2 = 5(2) - 6(1) = 4 = 2^2$, and $a_3 = 5(4) - 6(2) = 8 = 2^3$, so the closed form reproduces the recurrence.

### Common mistake

Supplying fewer constants than the order. A second-order recurrence needs two initial conditions; with only $a_0$ given, infinitely many solutions satisfy the recurrence and the "solution" is not determined.
