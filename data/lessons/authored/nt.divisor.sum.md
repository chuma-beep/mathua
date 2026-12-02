# The sum of the divisors

## Each prime contributes a series

The divisors of a prime power are the powers below it, so their sum is a geometric series. For the whole number, every divisor is a product of one choice from each prime's list, and the sum over all of them factors accordingly.

That factorisation is what turns a sum over many divisors into a product of small sums.

## Multiplying the series

Each prime contributes the series one plus p plus p squared up to its power, and the sum of the divisors is the product of those series. Expanding the product produces every combination once, which is exactly the divisor list.

The formula is finite and has a closed form, which is why a divisor sum can be computed from a factorisation rather than by enumeration.

## Perfect numbers

A number equals the sum of its proper divisors exactly when the divisor sum is twice the number. That is the definition of a perfect number, and it turns a question about a list of divisors into one equation.

The Euclid-Euler theorem then characterises the even perfect numbers by Mersenne primes, which is the historical reason this sum was studied at all.

## Theorem (the divisor-sum formula)

If $n=p_1^{a_1}\cdots p_r^{a_r}$ then $\sigma(n)=\prod_{i=1}^{r}\frac{p_i^{a_i+1}-1}{p_i-1}$.

## Proof

Expanding $\prod_i(1+p_i+\cdots+p_i^{a_i})$ yields exactly the terms $p_1^{b_1}\cdots p_r^{b_r}$ with $0\le b_i\le a_i$, each once. Those terms are the divisors of $n$, so the product is $\sigma(n)$. Each factor is a geometric sum, equal to $(p_i^{a_i+1}-1)/(p_i-1)$.

## Worked example

**Step 1.** $360=2^3\cdot3^2\cdot5$.

**Step 2.** Factor sums: $1+2+4+8=15$, $1+3+9=13$, $1+5=6$.

**Step 3.** Multiply: $\sigma(360)=15\cdot13\cdot6$.

**Answer.** $\sigma(360)=1170$.

**Check.** Using the closed forms: $(2^4-1)/(2-1)=15$, $(3^3-1)/(3-1)=26/2=13$, $(5^2-1)/(5-1)=24/4=6$. Same three numbers.

### Common mistake

Applying the geometric formula to only the largest prime power, or writing $(p^{a+1}-1)/p$ because the denominator is forgotten. For $p=3,a=2$ that gives $26/3$, which is not an integer and cannot be a divisor sum.
