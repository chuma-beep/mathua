# Dirichlet series of arithmetic functions

A Dirichlet series encodes an arithmetic function as a sum over the positive integers. Multiplication of series becomes Dirichlet convolution of the coefficients.

## Definition

For a sequence a(n), the Dirichlet series is the sum of a(n) n^{-s}. It converges in a right half-plane, and its abscissa of convergence depends on how fast a(n) grows.

## Products and convolution

The product of two Dirichlet series has coefficients given by Dirichlet convolution. This is why the divisor function generates the square of the zeta function.

## Coefficients of powers

In the k-th power of the zeta function, the coefficient at a prime power p^a is the binomial coefficient that counts ordered factorisations into k parts.

To check your understanding, write the series, multiply two series and expand a prime power.

A Dirichlet series turns convolution into multiplication, and prime powers expose the binomial coefficients behind that product.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Dirichlet series multiply by convolution)

If $A(s)=\sum a_nn^{-s}$ and $B(s)=\sum b_nn^{-s}$ converge absolutely, then
$$A(s)B(s)=\sum_{n\ge1}c_nn^{-s},\qquad c_n=\sum_{d\mid n}a_db_{n/d}.$$

## Proof

Absolute convergence lets us rearrange the double sum into groups of constant product $de=n$:
$$\sum_{d,e}a_db_e(de)^{-s}=\sum_{n}n^{-s}\sum_{d\mid n}a_db_{n/d}.$$
The rearrangement is valid because $\sum_{d,e}|a_db_e|(de)^{-\sigma}=\left(\sum|a_n|n^{-\sigma}\right)\left(\sum|b_n|n^{-\sigma}\right)<\infty$. So the set of absolutely convergent Dirichlet series is a ring under convolution, and the abscissa of the product is at most the sum of the abscissae.

### Common mistake

Multiplying coefficients pointwise, $c_n=a_nb_n$, instead of convolving: the product of $\zeta(s)$ with itself is $\sum d(n)n^{-s}$, not $\sum a_n^2n^{-s}$.

## Worked example

**Step 1.** Squaring $\zeta(s)=\sum n^{-s}$ gives $\zeta(s)^2=\sum d(n)n^{-s}$, where $d(n)$ counts divisors.

**Step 2.** At $s=2$ the coefficients are $d(1..5)=1,2,2,3,2$.

**Step 3.** Sum the first five terms: $1+\tfrac{2}{4}+\tfrac{2}{9}+\tfrac{3}{16}+\tfrac{2}{25}=1+0.5+0.2222+0.1875+0.08=1.9897$.

**Answer.** The partial sum is $1.9897$ against $\zeta(2)^2=(1.6449)^2=2.7058$; convergence is slow because $d(n)$ grows.

**Check.** Convolving the two coefficient lists directly: $(a*a)(4)=a_1a_4+a_2a_3+a_4a_1=1+1+1=3=d(4)$, which is the identity the theorem predicts.
