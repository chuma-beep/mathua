# Farey Sequences

## Farey Fractions

The Farey sequence of order n lists, in increasing order, every fraction between zero and one whose denominator is at most n, written in lowest terms. The sequence begins with zero over one and ends with one over one. Consecutive fractions satisfy a determinant relation that makes the sequence useful for rational approximation.

## The Length Formula

The length of the Farey sequence of order n is one plus the sum of Euler's totient function from one to n, with the totient of one counted as one. Each new denominator contributes exactly the fractions in lowest terms with that denominator, and there are phi of them. The length therefore grows quadratically with n.

## Mediants and Neighbours

Neighbouring Farey fractions have a mediant that lies between them and that first appears at a later order. This gives a systematic way to generate the sequence and to approximate real numbers by rationals with bounded denominator. The same structure underlies the continued fraction expansion of a real number.

## Theorem (neighbours in a Farey sequence)

If $a/b<c/d$ are consecutive in the Farey sequence $F_n$ of order $n$, then $bc-ad=1$, and their mediant $(a+c)/(b+d)$ is the fraction with smallest denominator strictly between them.

## Proof

The determinant is a nonzero integer, so $bc-ad\ge1$. If $bc-ad\ge2$ then the mediant $(a+c)/(b+d)$ satisfies
$$\frac ab<\frac{a+c}{b+d}<\frac cd,$$
and $b+d\le n$ would put it into $F_n$ between them, contradicting adjacency. So $bc-ad=1$.

For the denominator claim, suppose $a/b<e/f<c/d$. Then $e/f-a/b=(be-af)/(bf)\ge1/(bf)$ and $c/d-e/f=(cf-ed)/(df)\ge1/(df)$. Adding the two gaps, which total $1/(bd)$ by the determinant identity,
$$\frac{1}{bd}\ge\frac{1}{bf}+\frac{1}{df}=\frac{b+d}{bdf},$$
so $f\ge b+d$.

## Worked example

Work in $F_5$, whose terms between $\frac13$ and $\frac23$ are $\frac13,\frac25,\frac12,\frac35,\frac23$.

**Step 1.** Neighbours: $bc-ad=2\cdot3-1\cdot5=1$ for $\frac13,\frac25$.

**Step 2.** The mediant is $\frac{1+2}{3+5}=\frac38$.

**Step 3.** $\frac38\approx0.375$ lies between $0.333$ and $0.4$, and its denominator 8 exceeds 5, so it is not in $F_5$.

**Answer.** $\frac13$ and $\frac25$ are consecutive with determinant 1, and the smallest fraction between them has denominator $3+5=8$.

**Check.** The gap $\frac25-\frac13=\frac{1}{15}$ equals $1/(3\cdot5)$, as the determinant identity predicts.

### Common mistake

Assuming consecutive terms differ by $1/(bd)$ in general rather than exactly when the determinant is 1, or inserting the mediant without checking that its denominator is at most $n$.
