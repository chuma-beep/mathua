# Amicable numbers

Amicable numbers form pairs in which each number is the aliquot sum of the other. The smallest pair is 220 and 284.

## Aliquot sums

The aliquot sum s of n adds the proper divisors of n. It is the first half of the amicable test. The sum can be smaller, equal or larger than n.

## Amicable pairs

A pair n and m is amicable when s of n equals m and s of m equals n, with n different from m. Applying the aliquot map twice returns the starting number. Perfect numbers are the fixed points that are excluded from the pair definition.

## Finding the partner

For a number known to be in an amicable pair, the partner is its aliquot sum. Applying the aliquot sum to the partner returns the original number. If the second application does not return the original, the number has no partner in this sense.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (amicable pairs are common divisor sums)

Numbers $a\ne b$ are amicable exactly when $\sigma(a)=\sigma(b)=a+b$.

## Proof

If the pair is amicable then $s(a)=b$ and $s(b)=a$. Writing $s(n)=\sigma(n)-n$ gives $\sigma(a)=a+s(a)=a+b$ and likewise $\sigma(b)=b+s(b)=a+b$, so both divisor sums equal $a+b$. Conversely if $\sigma(a)=\sigma(b)=a+b$ then $s(a)=\sigma(a)-a=b$ and $s(b)=a$, which is the definition.

## Worked example

Verify the pair $(220,284)$.

**Step 1.** $220=2^{2}\cdot 5\cdot 11$, so $\sigma(220)=(1+2+4)(1+5)(1+11)=7\cdot 6\cdot 12=504$.

**Step 2.** $284=2^{2}\cdot 71$, so $\sigma(284)=7\cdot 72=504$.

**Step 3.** Compare with the sum: $220+284=504$.

**Answer.** Both divisor sums equal $504=220+284$, so the pair is amicable.

**Check.** $s(220)=504-220=284$ and $s(284)=504-284=220$, so each is the aliquot sum of the other.

### Common mistake

Checking only $s(a)=b$. Amicability is symmetric by definition, so a single direction only shows $a$ maps to $b$; both must be verified, and $a=b$ is excluded because a perfect number is not an amicable partner of itself.
