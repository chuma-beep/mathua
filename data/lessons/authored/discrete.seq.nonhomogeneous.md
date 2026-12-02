# Nonhomogeneous recurrences

A nonhomogeneous linear recurrence adds a forcing term to the homogeneous part. Its general solution is one particular solution plus the general homogeneous solution.

## Particular plus homogeneous

If \(a^{(p)}_n\) solves the full recurrence, then every solution is \(a^{(p)}_n+h_n\) with \(h_n\) homogeneous. The initial values fix the homogeneous constants.

## Guessing a particular solution

A polynomial forcing term suggests a polynomial particular solution, and an exponential forcing term suggests the same exponential unless it is already a homogeneous root.

## Resonance

When the forcing matches a homogeneous root, the guess must be multiplied by \(n\). Otherwise the substitution produces a zero left side.

To check your understanding, find one particular solution, match the forcing shape and check the homogeneous roots.

Nonhomogeneous recurrences split into a transient homogeneous part and a persistent forced part. Resonance is the case where the two parts share a rate.

## Theorem (particular plus homogeneous)

If $a^{(p)}_n$ is any solution of the nonhomogeneous recurrence $a_n = c_1a_{n-1} + \cdots + c_da_{n-d} + g(n)$ and $a^{(h)}_n$ ranges over the solutions of the homogeneous recurrence, then every solution has the form $a_n = a^{(p)}_n + a^{(h)}_n$.

## Proof

The difference of two solutions of the nonhomogeneous recurrence satisfies the homogeneous recurrence, because the forcing terms $g(n)$ cancel: $(a_n - b_n) = c_1(a_{n-1} - b_{n-1}) + \cdots + c_d(a_{n-d} - b_{n-d})$. Conversely, adding any homogeneous solution to a particular one returns a solution. The particular solutions are therefore exactly one coset of the homogeneous solution space.

## Worked example

Solve $a_n = 2a_{n-1} + 3$ with $a_0 = 1$.

**Step 1.** Try a constant particular solution $a^{(p)}_n = C$: $C = 2C + 3$, so $C = -3$.

**Step 2.** The homogeneous recurrence $a_n = 2a_{n-1}$ has solution $A\cdot 2^n$.

**Step 3.** General solution $a_n = A\cdot 2^n - 3$; the condition $a_0 = 1$ gives $A = 4$.

**Answer.** $a_n = 4\cdot 2^n - 3$.

**Check.** $a_1 = 4(2) - 3 = 5$ and the recurrence gives $2(1) + 3 = 5$; $a_2 = 16 - 3 = 13$ and the recurrence gives $2(5) + 3 = 13$.

### Common mistake

Using the homogeneous solution with no particular term. For $a_n = 2a_{n-1} + 3$ the guess $A2^n$ satisfies $a_n = 2a_{n-1}$ but not the recurrence, and it cannot produce the constant offset $-3$.
