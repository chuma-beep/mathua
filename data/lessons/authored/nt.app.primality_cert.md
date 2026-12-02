# Primality certificates

A primality certificate is a short proof that a number is prime. It is verified faster than the number can be tested from scratch.

## Pratt certificates

A Pratt certificate exhibits a primitive root and factors p minus one recursively. Each prime factor comes with its own certificate.

## Certificate size

The size of a Pratt certificate is governed by the factorisation of p minus one. Numbers whose predecessor is smooth have short certificates.

## Verification

The verifier checks the order of the primitive root and recurses on the factors. Every check is a modular exponentiation or a multiplication.

To check your understanding, exhibit a primitive root, count prime factors and check the order.

A certificate shifts work from the verifier to the prover, and its length measures how complicated the predecessor of p is.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Pocklington's criterion certifies primality)

Let $n-1=FR$ with $\gcd(F,R)=1$ and $F>\sqrt n$, and suppose the complete factorisation of $F$ is known. If for every prime $q\mid F$ there exists $a$ with
\[
a^{n-1}\equiv1\pmod n\quad\text{and}\quad\gcd\bigl(a^{(n-1)/q}-1,\,n\bigr)=1,
\]
then $n$ is prime.

## Proof

Let $p$ be a prime divisor of $n$. The first condition puts the order $\operatorname{ord}_p(a)$ in the group $(\mathbb Z/p)^{\times}$ dividing $n-1$. The second forbids it dividing $(n-1)/q$, so $q$ divides the order for every $q\mid F$; hence $F\mid\operatorname{ord}_p(a)$.

Orders divide $p-1$, so $F\mid p-1$ and therefore $p>F>\sqrt n$. If $n$ were composite it would have a prime divisor $p\le\sqrt n$, a contradiction.

## Worked example

Certify $n=31$ with $F=30=2\cdot3\cdot5$ and $a=3$.

**Step 1.** $n-1=30$, $\gcd(30,1)=1$, and $F=30>\sqrt{31}\approx5.57$.

**Step 2.** $3^{15}\equiv-1\pmod{31}$: since $3^{5}\equiv26$, $3^{10}\equiv25$, and $3^{15}\equiv25\cdot26=650\equiv30\equiv-1$. Then $3^{30}\equiv1$.

**Step 3.** Check each prime $q\mid30$: $q=2$ gives $\gcd(3^{15}-1,31)=\gcd(29,31)=1$; $q=3$ gives $3^{10}\equiv25$, so $\gcd(24,31)=1$; $q=5$ gives $3^{6}\equiv16$ and $\gcd(15,31)=1$.

**Answer.** All conditions hold, so $31$ is prime.

**Check.** The certificate is short — one base and three gcds — and it can be verified in about $\log n$ multiplications, whereas trial division would test every prime up to $5$.

### Common mistake

Supplying a witness $a$ only for some of the primes dividing $F$. A single missing $q$ leaves the possibility that $p-1$ gains only the other prime factors, so the conclusion $p>\sqrt n$ collapses. The other error is a partially factored $F$: Pocklington needs $F>\sqrt n$ **with** known factorisation, so an unfactored cofactor cannot simply be counted into $F$.
