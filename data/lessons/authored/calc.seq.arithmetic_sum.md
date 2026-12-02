# The sum of an arithmetic sequence

## Pairing the ends

An arithmetic sequence grows by a fixed difference each step, so its first and last terms average to the same value as its second and second-to-last, and so on. Pairing the terms from the ends gives a set of pairs all with the same sum.

That pairing is Gauss's method, and it reduces a sum of many terms to a multiplication.

## The average of the pair

Every pair has the same average, which is the average of the first and last terms. So the total is the number of terms times that average, and the formula is that sentence written in symbols.

The reason the method works is symmetry: the sequence is equally spaced, so reflecting it about its centre leaves the same list.

## Why the number of terms matters

The average of a pair is easy to compute but it is not the answer on its own: the total is the average multiplied by how many terms there are. Forgetting the count is the usual error, and it is invisible without checking the size of the result.

A quick estimate catches it: a sum of twenty terms each around ten must be near two hundred, not near ten.

## Theorem (sum of an arithmetic progression)

If $a_k=a_1+(k-1)d$, then
$$ S_n=\sum_{k=1}^n a_k=\frac{n(a_1+a_n)}{2}=\frac n2\big(2a_1+(n-1)d\big). $$

## Proof

Write the sum forwards and backwards:
$$ S_n=a_1+(a_1+d)+\cdots+a_n,\qquad
   S_n=a_n+(a_n-d)+\cdots+a_1 . $$
Adding term by term, each of the $n$ columns sums to $a_1+a_n$, so
$2S_n=n(a_1+a_n)$ and $S_n=n(a_1+a_n)/2$. Substituting
$a_n=a_1+(n-1)d$ gives the second form.

## Worked example

Compute $3+7+11+\cdots+99$.

**Step 1.** Identify $a_1=3$ and $d=4$. Solve $3+4(n-1)=99$:
$4(n-1)=96$, so $n=25$.

**Step 2.** Apply the formula:
$$ S_{25}=\frac{25(3+99)}{2}=25\cdot51=1275 . $$

**Answer.** The sum is $1275$.

**Check.** The alternative form gives
$\frac{25}{2}(2\cdot3+24\cdot4)=\frac{25}{2}(6+96)=25\cdot51=1275$, the same
value.

### Common mistake

Counting the terms as $(a_n-a_1)/d$, which gives $24$ here and loses the last
term. The count is $(a_n-a_1)/d+1$. A second slip is inserting $n$ where
$n-1$ belongs in $a_n=a_1+(n-1)d$.
