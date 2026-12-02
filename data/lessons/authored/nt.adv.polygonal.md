# Polygonal numbers

Polygonal numbers arrange dots into regular polygons. The s-gonal sequence is quadratic in the index, and its consecutive differences are arithmetic.

## The polygonal formula

The nth s-gonal number is ((s minus 2) n squared minus (s minus 4) n) divided by 2. For s equal to 3 it gives the triangular numbers, and for s equal to 4 it gives the squares. The formula is a quadratic polynomial in n.

## Recovering the index

Given an s-gonal value, solve the quadratic for the positive integer n. Testing successive indices is a safe method for small values. The index is unique because the sequence is increasing.

## Consecutive differences

The difference between the next and current s-gonal number is (s minus 2) n plus 1. This is an arithmetic sequence in n. It explains why polygonal numbers form a quadratic family.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (closed form of the polygonal numbers)

The $n$-th $k$-gonal number is $P_k(n)=\frac{(k-2)n^{2}-(k-4)n}{2}$, and these are exactly the numbers appearing on the $k$-gonal lattice with common difference $k-2$.

## Proof

The $k$-gonal numbers are defined so that consecutive differences grow by $k-2$: $P_k(1)=1$ and $P_k(n)-P_k(n-1)=1+(n-2)(k-2)$. Summing from $2$ to $n$,

$$P_k(n)=1+\sum_{j=2}^{n}\bigl(1+(j-2)(k-2)\bigr)=1+(n-1)+(k-2)\frac{(n-1)(n-2)}{2},$$

and expanding gives $\frac{(k-2)n^{2}-(k-4)n}{2}$. Conversely this quadratic satisfies $P_k(1)=1$ and the stated second difference $k-2$, so it is the polygonal sequence.

## Worked example

Compute the fourth pentagonal and hexagonal numbers.

**Step 1.** Pentagonal: $k=5$, so $P_5(4)=\frac{3\cdot 16-1\cdot 4}{2}=\frac{48-4}{2}=22$.

**Step 2.** Hexagonal: $k=6$, so $P_6(4)=\frac{4\cdot 16-2\cdot 4}{2}=\frac{64-8}{2}=28$.

**Step 3.** Check the differences for pentagonal: $1,5,12,22$ with gaps $4,7,10$, growing by $3=k-2$.

**Answer.** $P_5(4)=22$ and $P_6(4)=28$.

**Check.** For $k=4$ the formula gives squares $\frac{2n^{2}-0}{2}=n^{2}$, and $P_4(4)=16$, as expected.

### Common mistake

Using the index $n$ as the number of dots on a side without adding the extra dot of the figure. The formula already encodes that; substituting $k=5,n=4$ must give $22$, not $3\cdot 4+1=13$.
