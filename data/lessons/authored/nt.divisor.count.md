# Counting divisors

## From a factorisation

The number of positive divisors follows from the prime factorisation alone: each divisor is built by choosing, for every prime, how many of its copies to include. A divisor is therefore one choice per prime.

So counting divisors is counting the combinations of those choices, and no divisor has to be listed.

## Choosing an exponent for each prime

For a prime raised to a power, the available choices run from including none of its copies to including all of them, which is one more option than the exponent. The counts multiply across the primes because the choices for different primes are independent.

For a number whose factorisation is a square, that gives an odd divisor count, which is why a perfect square is the only kind of number with a square's worth of pairs.

## Why the exponents multiply

Choosing an exponent for one prime does not restrict the choices for another, so the number of combined choices is the product of the individual counts. That is the multiplication principle, and it is the same reasoning behind counting outcomes of independent events.

The formula is worth reading that way rather than memorising: the divisor count is a product of options, and each option is an exponent between zero and the prime's power.

## Theorem (the divisor-counting formula)

If $n=p_1^{a_1}\cdots p_r^{a_r}$ then $d(n)=\prod_{i=1}^{r}(a_i+1)$.

## Proof

Every divisor of $n$ is $p_1^{b_1}\cdots p_r^{b_r}$ with $0\le b_i\le a_i$, by unique factorisation. Choosing the divisor means choosing the exponent $b_i$ independently for each prime, and there are $a_i+1$ choices for $b_i$. The product rule of counting gives $\prod(a_i+1)$ divisors. Uniqueness of factorisation also shows no divisor is counted twice.

## Worked example

**Step 1.** Factor $360$. Dividing by primes: $360=2^3\cdot3^2\cdot5^1$.

**Step 2.** Read the exponents: $3,2,1$.

**Step 3.** Apply the formula: $d(360)=(3+1)(2+1)(1+1)=4\cdot3\cdot2$.

**Answer.** $d(360)=24$.

**Check.** List them by pairing: $1,2,4,8$ with $360,180,90,45$; $3,6,12,24$ with $120,60,30,15$; $5,10,20,40$ with $72,36,18,9$. That is $3\times8=24$ entries, all divisors, none repeated.

### Common mistake

Adding the exponents, giving $3+2+1=6$, instead of multiplying the incremented exponents. For $360$ the true count is 24, not 6 and not the number of primes.
