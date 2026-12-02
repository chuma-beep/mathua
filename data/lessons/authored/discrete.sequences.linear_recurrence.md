# Solving linear recurrences

A **linear homogeneous recurrence** expresses each term as a fixed linear combination of earlier terms, such as \(a_n = 5a_{n-1} - 6a_{n-2}\). Its solutions are built from the roots of a polynomial, and the initial conditions fix the coefficients.

## The characteristic equation

Substituting the guess \(a_n = r^n\) gives \(r^n = 5r^{n-1} - 6r^{n-2}\), and dividing by \(r^{n-2}\) leaves the **characteristic equation** \(r^2 - 5r + 6 = 0\). Its roots are 2 and 3, so both \(2^n\) and \(3^n\) solve the recurrence.

Because the recurrence is linear and homogeneous, any combination \(A \cdot 2^n + B \cdot 3^n\) also solves it. That is the general solution when the roots are distinct; a repeated root introduces a factor of \(n\).

## Initial conditions

The coefficients come from the first two terms. With \(a_0 = 2\) and \(a_1 = 5\), the equations are \(A + B = 2\) and \(2A + 3B = 5\). Subtracting twice the first from the second gives \(B = 1\), so \(A = 1\), and \(a_n = 2^n + 3^n\).

The check is a substitution rather than a rearrangement: \(a_0 = 1 + 1 = 2\), \(a_1 = 2 + 3 = 5\), and \(5a_{n-1} - 6a_{n-2} = 5(2^{n-1} + 3^{n-1}) - 6(2^{n-2} + 3^{n-2})\), which simplifies to \(2^n + 3^n\).

## Checking the closed form

A closed form can be written in more than one way, and equivalent expressions are equally correct: \(3^n + 2^n\) is the same function as \(2^n + 3^n\). What is not equivalent is a wrong combination, such as \(2 \cdot 3^n\), which satisfies the recurrence but not the initial conditions.

The general solution always has as many free coefficients as the order of the recurrence, and the initial conditions are what pin them down. A formula with the right roots and the wrong coefficients is the most common error, and substituting \(n = 0\) and \(n = 1\) catches it.

## Theorem (a linear recurrence and its initial data determine the sequence)

Let $a_n = c_1a_{n-1} + \cdots + c_da_{n-d}$ with $c_d \ne 0$. Given $a_0, \dots, a_{d-1}$, there is exactly one sequence satisfying the recurrence and those values.

## Proof

Uniqueness: suppose $a$ and $b$ agree on the first $d$ values. Induct on $n \ge d$; if they agree up to $n-1$, then $a_n = \sum c_ia_{n-i} = \sum c_ib_{n-i} = b_n$. Existence: define the terms one at a time by the recurrence; each step uses only earlier values, so the definition is legitimate and produces a sequence. The condition $c_d \ne 0$ ensures the recurrence genuinely has order $d$ rather than degenerating to a lower one.

## Worked example

Find the sequence with $a_n = 3a_{n-1} - 2a_{n-2}$, $a_0 = 1$, $a_1 = 2$.

**Step 1.** Characteristic polynomial $r^2 - 3r + 2 = (r-1)(r-2)$, roots $1$ and $2$.

**Step 2.** General solution $a_n = A + B\cdot 2^n$.

**Step 3.** Conditions: $A + B = 1$ and $A + 2B = 2$, giving $B = 1$ and $A = 0$.

**Answer.** $a_n = 2^n$.

**Check.** $a_2 = 3(2) - 2(1) = 4$, $a_3 = 3(4) - 2(2) = 8$, and $2^n$ gives $4$ and $8$.

### Common mistake

Supplying $d$ initial conditions but at the wrong indices. A recurrence valid for $n \ge 2$ of order two needs $a_0$ and $a_1$ (or $a_1$ and $a_2$); giving $a_1$ and $a_3$ leaves a gap the recurrence cannot fill.
