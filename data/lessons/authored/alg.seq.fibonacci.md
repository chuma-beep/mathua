# Fibonacci and Binet's formula

The Fibonacci sequence begins with two ones, and every later term is the sum of the two before it. The recurrence is simple enough to run by hand, and Binet's formula gives the same terms in closed form.

## The recurrence

The sequence is defined by \(F_1 = 1\), \(F_2 = 1\) and \(F_k = F_{k-1} + F_{k-2}\) for \(k \ge 3\). The first terms are 1, 1, 2, 3, 5, 8, 13 and 21.

Computing a term means stepping forward from the two known values. Each step uses only the previous two terms, so the arithmetic stays small even when the index grows.

The recurrence is the practical way to compute a specific term. It is exact, it needs no rounding and it works for every positive index.

## Neighbouring terms

Two consecutive Fibonacci numbers determine the next one by addition. If \(F_n = 13\) and \(F_{n+1} = 21\), then \(F_{n+2} = 34\).

The same pair also determines the previous term by subtraction, because \(F_{n-1} = F_{n+1} - F_n\). With 13 and 21, the previous term is 8.

This is why a table of Fibonacci values can be extended in either direction. Moving forward adds, and moving backward subtracts.

## The sum of the first n terms

The prefix sums have a compact identity: \(F_1 + F_2 + \cdots + F_n = F_{n+2} - 1\). Adding the first five terms gives \(1+1+2+3+5 = 12\), and \(F_7 - 1 = 13 - 1 = 12\).

The identity can be proved by induction. Adding the next term to a prefix sum shifts the right side by exactly that term, because \(F_{n+3} - F_{n+2} = F_{n+1}\).

Binet's formula expresses the same sequence with powers of the golden ratio. It is useful for estimates and for proving identities, while the recurrence remains the cleanest route to an exact term.

## Theorem (the Fibonacci recurrence and Binet's formula)

With $F_1=F_2=1$ and $F_{n}=F_{n-1}+F_{n-2}$,
$$F_n=\frac{\varphi^n-\psi^n}{\sqrt5},\qquad \varphi=\frac{1+\sqrt5}{2},\ \psi=\frac{1-\sqrt5}{2}.$$
The ratio $F_{n+1}/F_n$ tends to $\varphi\approx1.6180$, and $\sum_{k=1}^nF_k=F_{n+2}-1$.

## Proof

Both $\varphi$ and $\psi$ satisfy $x^2=x+1$, so each sequence $x^n$ obeys the recurrence. A linear combination also obeys it, and choosing coefficients to match $F_1=F_2=1$ gives Binet's formula; since the recurrence with two initial values has a unique solution, the formula holds for all $n$. Dividing consecutive terms and using $|\psi/\varphi|<1$ gives the limit $\varphi$. The sum identity follows by telescoping $F_k=F_{k+2}-F_{k+1}$.

## Worked example

Compute $F_7$ and check the sum identity.

**Step 1.** $1,1,2,3,5,8,13$, so $F_7=13$.

**Step 2.** $\varphi^7=29.0344$, $\psi^7=-0.0344$, difference $29.0689$.

**Step 3.** Divide by $\sqrt5=2.2361$: $13.0000$.

**Answer.** $F_7=13$; $\sum_{k=1}^7F_k=33=F_9-1=34-1$.

**Check.** The sum $1+1+2+3+5+8+13=33$, matching.

### Common mistake

Starting the recurrence at $F_0=0$ while indexing $F_1=1$ in a formula, which shifts every value by one place.
