# Schnirelmann density

Schnirelmann density is a worst-case density for sets of integers. It behaves well under sumsets and gives elementary additive bases.

## The definition

The density of a set is the infimum over n of the count up to n divided by n. It is smaller than the natural density when the set has gaps early.

## The sumset bound

If a set contains zero and has positive density, then a sum of enough copies covers all positive integers. The required number of copies is bounded by the reciprocal of the density.

## Applications

Schnirelmann used the density to prove that every integer is a sum of a bounded number of primes. The bound was large, but the method was elementary.

To check your understanding, count up to n, require zero and sum primes.

Schnirelmann density is a minimum rather than a limit, and that minimum is what makes the sumset bound uniform.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Schnirelmann density is superadditive)

For $A,B\subseteq\mathbb N_0$ with $0\in A\cap B$, the Schnirelmann densities satisfy
$$\sigma(A+B)\ \ge\ \sigma(A)+\sigma(B)-\sigma(A)\sigma(B),$$
where $\sigma(A)=\inf_{n\ge1}\dfrac{|A\cap[1,n]|}{n}$.

## Proof

Fix $n$ and write $A_n=A\cap[1,n]$, $a=|A_n|$. For each $b\in B\cap[1,n]$ the translate $A_n+b$ has $a$ elements inside $[1,2n]$. The complement count is the key: since $0\in A$, the interval $[1,n]$ is covered by $A_n$ together with the translates coming from $b\in B\setminus\{0\}$, and counting uncovered integers gives
$$|[1,n]\setminus(A+B)|\ \le\ n(1-\sigma(A))(1-\sigma(B)).$$
Dividing by $n$ and taking the infimum yields the stated inequality.

## Worked example

Let $\sigma(A)=\tfrac12$ and $\sigma(B)=\tfrac13$.

**Step 1.** Apply the inequality: $\sigma(A+B)\ge\tfrac12+\tfrac13-\tfrac16$.

**Step 2.** Compute: $\tfrac12+\tfrac13=\tfrac56$ and $\tfrac56-\tfrac16=\tfrac23$.

**Answer.** $\sigma(A+B)\ge\tfrac23$.

**Check.** With $A$ the even numbers and $B$ the multiples of 3, $A+B$ contains every integer except those $\equiv1\pmod6$... in fact every integer is even plus a multiple of three when residues match, so the true density is $1\ge\tfrac23$, consistent with the bound being an inequality.

### Common mistake

Using natural density instead of Schnirelmann density. Natural density is not superadditive in this form, and Schnirelmann's theorem depends on the infimum over all prefixes.
