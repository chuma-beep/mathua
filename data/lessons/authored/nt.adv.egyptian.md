# Egyptian fractions

An Egyptian fraction writes a rational as a sum of distinct unit fractions. The greedy algorithm chooses the largest unit fraction that does not exceed the remainder.

## The greedy algorithm

For a fraction a over b, the first denominator is the ceiling of b over a. That is the smallest d with 1 over d at most a over b. Subtract the unit fraction and repeat on the remainder.

## The next denominator

After subtracting 1 over d, reduce the remainder and take the ceiling of its reciprocal. That is the next denominator. The numerators stay positive and the process terminates for positive rationals.

## The unit-fraction identity

The identity 1 over n equals 1 over n plus 1 plus 1 over n times n plus 1 splits a unit fraction into two. The larger denominator is n times n plus 1. This identity is a useful shortcut in Egyptian-fraction exercises.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the greedy algorithm terminates)

For any rational $\frac{a}{b}$ with $0<\frac{a}{b}<1$, the greedy step $\frac{a}{b}\to\frac{a}{b}-\frac{1}{q}$ with $q=\left\lceil\frac{b}{a}\right\rceil$ produces a strictly smaller positive numerator, so the process terminates in a sum of distinct unit fractions.

## Proof

Write $q=\lceil b/a\rceil$, so $q-1<\frac{b}{a}\le q$, that is $aq-b\ge0$ and $a(q-1)<b$. After the step,

$$\frac{a}{b}-\frac{1}{q}=\frac{aq-b}{bq}=\frac{a'}{b'},\qquad a'=aq-b<b,$$

because $a(q-1)<b$ gives $aq-b<a$. The numerator is a non-negative integer below $a$, and it cannot be zero since $\frac{a}{b}\ne\frac{1}{q}$ would require $b=aq$, contradicting $a(q-1)<b$ unless $a=0$. Hence the numerator strictly decreases, the process cannot continue forever, and every step adds a unit fraction larger than all remaining ones, so the denominators are distinct.

## Worked example

Expand $\frac{4}{13}$.

**Step 1.** $q=\lceil 13/4\rceil=4$, so subtract $\frac14$: $\frac{4}{13}-\frac14=\frac{16-13}{52}=\frac{3}{52}$.

**Step 2.** $q=\lceil 52/3\rceil=18$, so subtract $\frac1{18}$: $\frac{3}{52}-\frac1{18}=\frac{54-52}{936}=\frac{2}{936}=\frac{1}{468}$.

**Step 3.** The remainder is already a unit fraction.

**Answer.** $\frac{4}{13}=\frac14+\frac1{18}+\frac1{468}$.

**Check.** Over the common denominator $468$: $\frac{117}{468}+\frac{26}{468}+\frac{1}{468}=\frac{144}{468}=\frac{4}{13}$, since $144\cdot 13=1872=4\cdot 468$.

### Common mistake

Choosing the nearest unit fraction instead of the largest one below the target. Taking $\frac15$ for $\frac{4}{13}$ leaves a negative remainder, and taking a smaller unit fraction than $\frac1q$ can break the numerator decrease that makes the algorithm terminate.
