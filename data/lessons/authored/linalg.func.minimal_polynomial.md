# The minimal polynomial

The minimal polynomial of a matrix is the monic polynomial of least degree that annihilates it. It divides the characteristic polynomial and shares its roots.

## Degree

The minimal polynomial has degree at most the size of the matrix. Equality holds exactly when the matrix is cyclic.

## Roots

Its roots are precisely the eigenvalues. The exponent of a root is the size of the largest Jordan block for that eigenvalue.

## Divisibility

The minimal polynomial divides the characteristic polynomial. The quotient records the repeated-block structure.

To check your understanding, bound by the size, list the eigenvalues and divide the characteristic polynomial.

The minimal polynomial is the smallest algebraic certificate that a matrix satisfies.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the minimal polynomial divides the characteristic polynomial)

The minimal polynomial $m_T$ is the monic generator of $\{p:p(T)=0\}$; it divides $\chi_T$, has exactly the same distinct roots, and $\deg m_T\le\dim V$.

## Proof

The set of annihilating polynomials is an ideal of $\mathbb F[t]$, hence principal, so $m_T$ exists and divides every annihilating polynomial, in particular $\chi_T$ by Cayley-Hamilton. If $\lambda$ is a root of $\chi_T$ then $\lambda$ is an eigenvalue with eigenvector $v$, and $m_T(T)v=m_T(\lambda)v=0$ forces $m_T(\lambda)=0$; conversely roots of $m_T$ are roots of $\chi_T$. The degree bound follows because $I,T,\dots,T^{n}$ are dependent.

## Worked example

Let $A=\mathrm{diag}(2,2,3)$.

**Step 1.** $\chi_A=(t-2)^2(t-3)$.

**Step 2.** Test $(t-2)(t-3)$: at the diagonal entries it gives $0\cdot(-1)=0$ for 2 and $1\cdot0=0$ for 3, so the matrix is annihilated.

**Step 3.** Neither $t-2$ nor $t-3$ alone kills $A$, so the minimal polynomial is $(t-2)(t-3)$.

**Answer.** $m_A=(t-2)(t-3)$, of degree 2 against $\deg\chi_A=3$.

**Check.** $A-2I$ and $A-3I$ are both nonzero, so no linear factor suffices.

### Common mistake

Assuming $m_T=\chi_T$ always; repeated eigenvalues on distinct blocks, as here, make the minimal polynomial smaller.
