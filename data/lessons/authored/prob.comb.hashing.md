# Hashing collisions

Hashing maps keys to buckets. Collisions are unavoidable, and their number is an occupancy problem in disguise.

## Expected collisions

With \(m\) keys and \(n\) buckets, the expected number of colliding pairs is \(\binom{m}{2}/n\).

## Load factor

The ratio \(m/n\) controls the average bucket length and therefore the cost of a lookup.

## Universal hashing

A family is universal when every distinct pair collides with probability at most \(1/n\), which bounds the expected collision count.

To check your understanding, count the key pairs, divide keys by buckets and bound a pair collision.

Hashing is balls into bins with a cost model.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Collisions and universal hashing)

Place \(m\) keys independently and uniformly into \(n\) buckets. The expected
number of colliding pairs is
\[
\binom{m}{2}\frac1n = \frac{m(m-1)}{2n}.
\]
If the hash family is universal, so that every distinct pair collides with
probability at most \(1/n\), then the expected number of keys found in the bucket of
a given key, including the key itself, is at most
\[
1+\frac{m-1}{n}.
\]

## Proof

For each unordered pair \(\{i,j\}\) let \(I_{ij}\) be the indicator that the two
keys land in the same bucket. Uniformity gives \(\mathbb{E}[I_{ij}]=1/n\), and
linearity over the \(\binom{m}{2}\) pairs gives the first claim. For the lookup, fix
a key \(x\). Every other key \(y\) shares the bucket of \(x\) with probability at
most \(1/n\) by universality, so summing over the \(m-1\) other keys and adding
\(x\) itself gives the second claim. No independence between pairs is needed, only
linearity of expectation.

## Worked example

Take \(m=1000\) keys and \(n=10000\) buckets. The expected number of colliding
pairs is
\[
\frac{1000\cdot 999}{2\cdot 10000} = \frac{499500}{10000} = 49.95.
\]
The load factor is \(m/n=0.1\), so a successful lookup probes
\(1+999/10000=1.0999\) keys on average.

**Answer.** \(49.95\) colliding pairs and about \(1.10\) probes per lookup.

**Check.** \(1000\cdot 999=999000\), half of that is \(499500\), and dividing by \(10000\)
gives \(49.95\). The probe count is \(1+0.0999=1.0999\).

### Common mistake

A universal family does not prevent collisions. It guarantees that each pair
collides with probability at most \(1/n\), which bounds the average bucket length,
not the worst case. Two particular keys may still collide with certainty, and some
bucket may be long; universality controls expectation.
