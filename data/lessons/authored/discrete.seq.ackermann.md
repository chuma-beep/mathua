# The Ackermann function

The Ackermann function is a recursive function that grows faster than any primitive recursive function. Its definition is simple, but the resulting values dwarf tower notation almost immediately.

## The definition

\(A(0,n)=n+1\), \(A(m+1,0)=A(m,1)\), and \(A(m+1,n+1)=A(m,A(m+1,n))\). The recursion nests one level deeper at every step.

## Growth

\(A(1,n)=n+2\), \(A(2,n)=2n+3\), and \(A(3,n)=2^{n+3}-3\). Even the fourth row is a tower of powers.

## Non-primitive recursion

Primitive recursion bounds the number of nested loops in advance. Ackermann's nesting depends on the input, which is exactly what primitive recursion forbids.

To check your understanding, apply the base cases, derive the first rows and bound primitive loops.

Ackermann's function is the standard witness that not every computable function is primitive recursive. Totality and fast growth coexist with a three-line definition.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Ackermann function is total)

The function defined by $A(0,n) = n+1$, $A(m,0) = A(m-1,1)$ and $A(m,n) = A(m-1, A(m,n-1))$ for $m, n \ge 0$ is defined for every pair.

## Proof

Induct on $m$ with a nested induction on $n$. For $m = 0$ the value is $n+1$. Assume $A(m-1, \cdot)$ is total. Then $A(m,0) = A(m-1,1)$ is defined. If $A(m,n-1)$ is defined, the inner call $A(m,n-1)$ returns a number, and $A(m,n) = A(m-1, A(m,n-1))$ is defined by the outer hypothesis. So $A(m,n)$ is defined for all $n$. The recursion terminates because every call is to a lexicographically smaller pair: $A(m,n-1)$ decreases $n$ and $A(m-1,\cdot)$ decreases $m$.

## Worked example

Compute $A(2,2)$.

**Step 1.** $A(2,2) = A(1, A(2,1))$.

**Step 2.** $A(2,1) = A(1, A(2,0))$ and $A(2,0) = A(1,1)$.

**Step 3.** $A(1,1) = A(0, A(1,0)) = A(0, A(0,1)) = A(0,2) = 3$.

**Step 4.** So $A(2,1) = A(1,3) = A(0, A(1,2))$, and $A(1,2) = A(0, A(1,1)) = A(0,3) = 4$, giving $A(1,3) = A(0,4) = 5$.

**Step 5.** Finally $A(2,2) = A(1,5) = A(0, A(1,4))$, with $A(1,4) = A(0,5) = 6$, so $A(2,2) = A(0,6) = 7$.

**Answer.** $A(2,2) = 7$.

**Check.** The pattern $A(2,n) = 2n+3$ gives $A(2,2) = 7$, matching the computation; $A(3,3) = 61$ continues the pattern $A(3,n) = 2^{n+3} - 3$.

### Common mistake

Evaluating the inner argument as if it were an index. In $A(m,n) = A(m-1, A(m,n-1))$ the second argument of the outer call is the *value* $A(m,n-1)$, not $n-1$; using $n-1$ gives a different, smaller function.
