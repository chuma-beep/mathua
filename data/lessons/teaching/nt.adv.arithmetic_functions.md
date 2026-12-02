# Arithmetic Functions and Dirichlet Convolution

## Divisor Functions

An arithmetic function assigns a number to each positive integer. The divisor function d(n) counts divisors, the sum-of-divisors function sigma(n) adds them, and Euler's totient phi(n) counts the integers up to n that are coprime to n. These functions are the vocabulary in which much of elementary number theory is written.

## Dirichlet Convolution

The Dirichlet convolution of two arithmetic functions is defined by summing over pairs whose product is n. Convolution turns the pointwise product of Dirichlet series into a new function and makes the divisor sum the convolution of the constant function one with the identity. The Mobius function is the inverse of the constant function under this operation.

## Multiplicative Functions

Many arithmetic functions are multiplicative, meaning that their value on a product of coprime arguments is the product of their values. A multiplicative function is therefore determined by its values on prime powers. This reduces a computation on a large integer to a small table indexed by the primes that divide it.

## Theorem (Dirichlet convolution preserves multiplicativity)

For arithmetic functions $f,g$ define $(f*g)(n)=\sum_{d\mid n}f(d)g(n/d)$. If $f$ and $g$ are multiplicative then so is $f*g$, and convolution is commutative and associative with identity $\varepsilon$ where $\varepsilon(1)=1$ and $\varepsilon(n)=0$ for $n>1$.

## Proof

Let $\gcd(m,n)=1$. Divisors of $mn$ factor uniquely as $d=d_1d_2$ with $d_1\mid m$, $d_2\mid n$, so
$$(f*g)(mn)=\sum_{d_1\mid m}\sum_{d_2\mid n} f(d_1d_2)\,g\!\left(\frac{m}{d_1}\frac{n}{d_2}\right)=\Big(\sum_{d_1\mid m}f(d_1)g(m/d_1)\Big)\Big(\sum_{d_2\mid n}f(d_2)g(n/d_2)\Big),$$
using multiplicativity of $f$ and $g$ on coprime arguments. Commutativity follows from the substitution $d\mapsto n/d$; associativity by regrouping the double sum; and $\varepsilon$ is immediate from the definition.

## Worked example

**Step 1.** Let $f=g=d$, the divisor-counting function.

**Step 2.** Divisors of 4 are $1,2,4$.

**Step 3.** Terms: $d(1)d(4)=1\cdot3$, $d(2)d(2)=2\cdot2$, $d(4)d(1)=3\cdot1$.

**Step 4.** Add: $3+4+3=10$.

**Answer.** $(d*d)(4)=10$.

**Check.** With $\varphi$ and the constant function $1$, $(\varphi*1)(12)=\sum_{d\mid12}\varphi(d)=12$, the identity function, exactly as the divisor-sum theorem predicts.

### Common mistake

Convolving pointwise, $f(n)g(n)$, which is not the Dirichlet product. For $n=4$ that would give $3\cdot3=9$ instead of 10.
