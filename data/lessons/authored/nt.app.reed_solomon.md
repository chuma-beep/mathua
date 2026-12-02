# Reed-Solomon error correction

Reed-Solomon codes evaluate polynomials at many points. Redundancy lets the receiver correct errors rather than merely detect them.

## The code

A message of k symbols becomes a polynomial of degree less than k. The codeword evaluates it at n distinct field elements, so n must not exceed the field size.

## The redundancy

The difference between n and k is the number of parity symbols. More redundancy means more errors can be corrected or more erasures recovered.

## Error correction

A code with n minus k parity symbols corrects half that many errors. The bound comes from needing two errors to move a word to another codeword.

To check your understanding, choose the field size, subtract dimension and halve the redundancy.

Reed-Solomon coding is interpolation with slack, and the slack is exactly the distance between codewords.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Reed–Solomon codes meet the Singleton bound)

Let $q$ be a prime power, $n\le q$, $1\le k\le n$. Evaluate polynomials of degree $\le k-1$ at $n$ distinct points $x_1,\dots,x_n\in\mathbb F_q$. The resulting code $C$ has length $n$, dimension $k$ and minimum distance
\[
d=n-k+1 .
\]

## Proof

The map $f\mapsto(f(x_1),\dots,f(x_n))$ is linear and injective: a nonzero polynomial of degree $\le k-1$ has at most $k-1$ roots, so it cannot vanish at all $n\ge k$ evaluation points. Hence the dimension is $k$, since the space of such polynomials has dimension $k$.

If two codewords $f,g$ agree in $n-d$ positions, then $f-g$ has $n-d$ roots. If $n-d\ge k$ then $f-g$ is the zero polynomial and the codewords coincide. So any two distinct codewords differ in at least $n-k+1$ positions, giving $d\ge n-k+1$. The Singleton bound gives $d\le n-k+1$, so equality holds.

## Worked example

Take $q=7$, $k=3$, evaluation points $1,\dots,6$, and $f(x)=3+2x+x^{2}$.

**Step 1.** Evaluate: $f(1)=6$, $f(2)=11\equiv4$, $f(3)=18\equiv4$, $f(4)=27\equiv6$, $f(5)=38\equiv3$, $f(6)=51\equiv2$. Codeword $(6,4,4,6,3,2)$.

**Step 2.** Suppose the received word is $(6,4,4,6,3,5)$; the last entry is corrupted. Two errors are impossible to correct here, but $d=n-k+1=4$, so up to one error is correctable.

**Step 3.** Interpolate from the first three positions: with $f=a+bx+cx^{2}$, the equations are $a+b+c=6$, $a+2b+4c=4$, $a+3b+9c=4$ mod $7$. Subtracting gives $b+3c\equiv5$ and $b+5c\equiv0$, so $2c\equiv2$ and $c=1$, then $b\equiv2$ and $a=3$.

**Answer.** The interpolated polynomial $3+2x+x^{2}$ has $f(6)=2\ne5$, so position $6$ is the error and the corrected word is $(6,4,4,6,3,2)$.

**Check.** The recovered polynomial agrees with the other five positions, and $d=4$ means a single error cannot be confused with a codeword, since that would require distance at most $2$.

### Common mistake

Choosing $n>q$. Distinct evaluation points must exist in the field, so a Reed–Solomon code over $\mathbb F_q$ has length at most $q$; an $[n,k]$ code with $n>q$ must use an extension field or a different construction.
