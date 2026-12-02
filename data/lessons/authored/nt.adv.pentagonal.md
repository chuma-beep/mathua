# Pentagonal numbers

Pentagonal numbers are the five-sided case of the polygonal family. They also appear in Euler's partition recurrence and in the theory of modular forms.

## The pentagonal sequence

The nth pentagonal number is n times 3n minus 1 divided by 2. The sequence begins 1, 5, 12, 22 and 35. It is the s equal to 5 case of the polygonal formula.

## The inverse index

Given a pentagonal value, solve n times 3n minus 1 divided by 2 equal to the value. The positive root is the index. For small values, testing successive indices is quicker.

## Counting pentagonal numbers

The pentagonal numbers grow quadratically, so only about the square root of a bound of them fit below it. Count by generating terms until the next one exceeds the bound. The count is the index of the largest term that fits.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Euler's pentagonal number recurrence)

Let $p(n)$ be the number of partitions of $n$ and $\omega(k)=\frac{k(3k-1)}{2}$ the pentagonal numbers. Then

$$p(n)=\sum_{k\ne 0}(-1)^{k-1}p\bigl(n-\omega(k)\bigr),$$

with $p(m)=0$ for $m<0$ and $p(0)=1$.

## Proof

Euler's pentagonal number theorem states $\prod_{m\ge1}(1-x^{m})=\sum_{k\in\mathbb Z}(-1)^{k}x^{k(3k-1)/2}$, whose exponents are $0,1,2,5,7,12,15,\dots$. The generating function of $p$ is $\sum p(n)x^{n}=\prod_{m\ge1}(1-x^{m})^{-1}$, so multiplying the two series gives $1$. Comparing the coefficient of $x^{n}$ in $\bigl(\sum p(n)x^{n}\bigr)\bigl(\sum(-1)^{k}x^{\omega(k)}\bigr)=1$ yields $p(n)-\sum_{k\ne0}(-1)^{k-1}p(n-\omega(k))=0$ for $n\ge1$, which is the recurrence.

## Worked example

Compute $p(5)$ from $p(0),\dots,p(4)$.

**Step 1.** Known values: $p(0)=1$, $p(1)=1$, $p(2)=2$, $p(3)=3$, $p(4)=5$.

**Step 2.** The pentagonal numbers up to $5$ are $1,2,5$, with signs $+,-,+$.

**Step 3.** So $p(5)=p(4)+p(3)-p(0)=5+3-1=7$.

**Answer.** $p(5)=7$, namely $5$, $4+1$, $3+2$, $3+1+1$, $2+2+1$, $2+1+1+1$, $1+1+1+1+1$.

**Check.** Listing the seven partitions confirms it; the next step gives $p(6)=p(5)+p(4)-p(1)=7+5-1=11$, and the direct count of partitions of $6$ is $11$.

### Common mistake

Alternating the signs as $+,-,+$ on the *partition* indices instead of on the pentagonal offsets. The sign belongs to $k$ in $\omega(k)$: for $n=8$ the offsets $7$ and $1$ both carry sign $+$, so $p(8)=p(7)+p(6)-p(3)-p(2)$, not four plus signs.
