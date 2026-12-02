# The Singleton bound

The Singleton bound says a code of length \(n\), size \(M\) and minimum distance \(d\) over an alphabet of size \(q\) satisfies \(M\le q^{n-d+1}\). Codes meeting it are called MDS.

## The bound

Puncturing the last \(d-1\) coordinates must leave distinct words, otherwise two codewords would differ in at most \(d-1\) places. Hence \(M\le q^{n-d+1}\).

## MDS codes

Reed-Solomon codes meet the bound with equality. Their parameters are optimal for the given length and distance.

## Consequences

The bound limits how much redundancy is needed. It is weaker than the Hamming bound for some parameter ranges and stronger for others.

To check your understanding, puncture the last coordinates, check equality and compare with Hamming.

The Singleton bound is a puncturing argument, not a sphere-packing one. It is the right tool when the alphabet is large and the distance is the design target.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Singleton bound)

For any code over an alphabet of size $q$ with length $n$, size $M$ and minimum distance $d$, the inequality $M\le q^{\,n-d+1}$ holds; for a linear $[n,k,d]$ code this is $d\le n-k+1$.

## Proof

Puncture the code by deleting any $d-1$ coordinates. Two distinct codewords differ in at least $d$ positions, so after deleting only $d-1$ of them they still differ in at least one position. The punctured words are therefore all distinct, and each one is a word of length $n-d+1$ over an alphabet of size $q$, so there are at most $q^{n-d+1}$ of them. Hence $M\le q^{n-d+1}$. For a linear code $M=q^k$, and taking logarithms gives $k\le n-d+1$, that is $d\le n-k+1$.

## Worked example

Let $n=6$, $k=2$ over $\mathbb F_7$, so $q=7$ with $M=49$. The bound gives $d\le6-2+1=5$. The Reed–Solomon code that evaluates quadratic-free linear polynomials $f(x)=a+bx$ at the six nonzero points of $\mathbb F_7$ has exactly $d=5$: two distinct linear polynomials agree in at most one point, so their codewords differ in at least five of six positions.

**Answer.** The bound $d\le5$ is attained, and such a code is called MDS.

**Check.** Counting pairs of codewords agreeing in two positions would force a linear polynomial to have two roots, which is impossible, so no larger distance is available.

### Common mistake

The bound is an upper limit on $d$, so a code with $d$ far below $n-k+1$ does not violate anything; it is merely not optimal. Reading the inequality backwards, as a guarantee that $d=n-k+1$, is the error.
