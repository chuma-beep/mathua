# Counting Goldbach partitions

A Goldbach partition writes an even number as a sum of two primes. Counting them turns Goldbach's conjecture into a quantitative statement.

## The count

The number of Goldbach partitions of n counts unordered pairs of primes summing to n. It is zero exactly when Goldbach fails for n.

## Small values

Eight has one partition, ten has two, and twelve has one. The count fluctuates with the arithmetic of n rather than growing monotonically.

## The asymptotic

The Hardy-Littlewood circle method predicts the count up to a singular series. The prediction is accurate and remains unproved in full.

To check your understanding, list prime pairs, test a small even and name the method.

Counting Goldbach partitions is the quantitative form of the conjecture, and the count depends on the prime factors of n.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the singular series controls the count)

If $r(n)$ counts unordered Goldbach representations of an even $n$, then $r(n)=\mathfrak S(n)\,n/(\log n)^2\,(1+o(1))$ where $\mathfrak S(n)>0$ depends only on the odd prime divisors of $n$. In particular $r(n)\to\infty$, so Goldbach's conjecture would follow from any proof that the asymptotic holds for every even $n$.

## Proof sketch

Same circle-method decomposition as for three primes, with two variables. The main term factors into a product of local densities $\mathfrak S(n)=\prod_p \beta_p(n)$, where $\beta_p$ measures the proportion of residue pairs mod $p$ summing to $n$ with both non-zero; $\beta_2=1$ for even $n$, and $\beta_p=(p-1)/(p-2)$ when $p\mid n$, $1-1/(p-1)^2$ otherwise. Positivity of the product is what makes the count grow.

## Worked example

Compare $r(100)$ and $r(1000)$.

**Step 1.** $r(100)=6$ from the listed pairs, with $100/(\log100)^2=4.715$.

**Step 2.** $1000/(\log1000)^2=1000/47.70=20.96$, and the singular series for $1000=2^3\cdot5^3$ has the $p=5$ factor $4/3$ again, so the estimate is about $2\cdot1.32\cdot20.96/2\approx27.7$.

**Step 3.** The exact count is $r(1000)=28$.

**Answer.** $r(100)=6$ and $r(1000)=28$, growing roughly like $n/(\log n)^2$.

**Check.** The ratio $28/6\approx4.67$ is close to the predicted ratio of the $n/(\log n)^2$ factors, $20.96/4.715=4.44$, with the small difference from the singular series.

### Common mistake

Believing the asymptotic is proved. It is conditional on unproved input about zeros of Dirichlet $L$-functions and on the binary problem being out of reach; only the ternary (three-prime) case is settled.
