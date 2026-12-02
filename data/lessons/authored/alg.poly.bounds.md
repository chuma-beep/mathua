# Upper and lower bounds for roots

Before a root is found, its possible size can be bounded. Two classical tools do that work. The rational root theorem narrows the search to a finite list of candidates, and Cauchy's bound puts every real root inside a symmetric interval.

## Divisors of the constant term

For a monic polynomial with integer coefficients, every integer root divides the constant term. If \(P(x) = x^3 - 4x + 6\), then any integer root must be a divisor of 6. The positive divisors are 1, 2, 3 and 6, and each one has a negative partner.

The test is quick because a divisor list is short. It also tells you when to stop looking: if none of the divisors makes the polynomial zero, the polynomial has no integer roots at all.

The statement needs the polynomial to be monic. When the leading coefficient is not one, the rational root theorem replaces the integer test with a fraction test.

## Cauchy's bound

Cauchy's bound says every real root satisfies \(|x| < 1 + \max |a_i| / |a_n|\), where \(a_n\) is the leading coefficient and the maximum runs over the other coefficients. The right side is an upper bound on the absolute value of every root.

For \(P(x) = x^3 - 4x + 6\) the largest lower coefficient in absolute value is 6, and the leading coefficient is 1. The bound is \(1 + 6 = 7\), so every real root lies between -7 and 7.

The bound is often loose. A polynomial can satisfy it comfortably while its roots sit much closer to zero. Its value is that it turns an unbounded search into a finite interval.

## Candidates from the rational root theorem

For a polynomial with integer coefficients, every rational root written in lowest terms has a numerator that divides the constant term and a denominator that divides the leading coefficient. Each numerator and denominator pair produces one positive and one negative candidate.

If the constant term has 4 positive divisors and the leading coefficient has 2, the theorem produces \(2 \times 4 \times 2 = 16\) signed candidates. The list may contain repeats after reduction, but it is still finite.

Testing candidates is the last step. A candidate that survives is a root. A candidate that fails is discarded, and the bound and divisor counts explain why the list was complete in the first place.

## Theorem (Cauchy's root bound)

Every real root $r$ of $p(x)=a_nx^n+\cdots+a_0$ with $a_n\neq0$ satisfies $|r|\le1+\max_{i<n}|a_i/a_n|$.

## Proof

Suppose $|r|>1$. From $a_nr^n=-\sum_{i<n}a_ir^i$ we get $|a_n||r|^n\le M\sum_{i<n}|r|^i<M|r|^n/(|r|-1)$ with $M=\max|a_i|$, so $|r|-1<M/|a_n|$. Hence any root with $|r|>1$ obeys the stated bound, and roots with $|r|\le1$ do too.

## Worked example

Bound the roots of $x^3-2x^2-5x+6$.

**Step 1.** $a_n=1$ and the largest coefficient modulus among the others is $6$.

**Step 2.** The bound is $1+6=7$.

**Step 3.** The roots are $1$, $3$, $-2$, all below 7.

**Answer.** $|r|\le7$.

**Check.** $3\le7$ and $|-2|\le7$, as claimed, so the bound is valid though not tight.

### Common mistake

Reading the bound as the largest root; it is an upper limit, often loose by a factor of two or more.
