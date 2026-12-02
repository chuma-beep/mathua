# The Argument Principle

## Zeros and poles

The argument principle relates the change in the argument of an analytic function along a closed contour to the zeros and poles inside. For a function meromorphic inside a simple closed contour with no zeros or poles on the contour, the change in argument divided by two pi equals the number of zeros minus the number of poles, counted with multiplicity.

The statement is a bookkeeping device for the winding number. As the contour is traversed, the image curve winds around the origin once for each zero and once in the opposite direction for each pole. The total winding is the difference. This is why the principle is also called the argument principle or the principle of the argument.

To apply it, factor the function near each zero or pole. A zero of order m contributes m, and a pole of order m contributes minus m. The contour must avoid all of these points, so small circles around them are excluded if necessary. The change in argument is then computed along the remaining curve.

## The winding contribution

The change in argument is a real number, but it is only defined modulo two pi until we choose a continuous branch along the contour. The total change is an integer multiple of two pi precisely because the image curve is closed. That integer is the winding number of the image around the origin.

For a rational function, the argument principle gives the difference between the number of zeros and the number of poles. If the function is a polynomial, there are no poles, so the change in argument counts the zeros. This is the usual way to count roots inside a contour without solving the equation.

Computing the change directly is often harder than counting zeros and poles. The principle is most useful in the other direction: known zeros and poles predict the winding, which can then be used to analyze stability or to prove that a curve surrounds the origin. In control theory this becomes the Nyquist criterion.

## Rouche as a consequence

Rouche's theorem compares two analytic functions on a contour. If one function is strictly larger than the other on the contour, then the two functions have the same number of zeros inside. The proof applies the argument principle to the family that interpolates between them and notes that the winding number cannot change without a zero on the contour.

The usual application counts zeros of a complicated polynomial by comparing it with its dominant term on a large circle. For example, a polynomial of degree n is dominated by its leading term on a sufficiently large circle, so it has n zeros counting multiplicity. This proves the fundamental theorem of algebra without solving the equation.

Rouche is also useful for locating zeros in a region. Choose a comparison function whose zeros are known and verify the strict inequality on the boundary. The conclusion is local to the region, so different regions can be handled separately. The strict inequality is essential; equality on the contour allows the count to change.

## Theorem (argument principle)

Let $f$ be meromorphic on a domain containing the closed disc bounded by a simple closed contour $\gamma$, with no zeros or poles on $\gamma$. Then
$$ \frac{1}{2\pi i}\oint_\gamma \frac{f'(z)}{f(z)}\,dz = N - P, $$
where $N$ and $P$ count zeros and poles inside $\gamma$ with multiplicity.

## Proof

Near a zero of order $m$, write $f=(z-z_0)^m h$ with $h$ non-zero and analytic. Then $f'/f=m/(z-z_0)+h'/h$, where $h'/h$ is analytic, so the residue of $f'/f$ there is $m$. Near a pole of order $k$, $f=(z-z_0)^{-k}h$ gives $f'/f=-k/(z-z_0)+h'/h$ and residue $-k$. Everywhere else $f'/f$ is analytic. The residue theorem sums the residues, giving $N-P$.

## Worked example

Take $f(z)=z^3(z-1)$ and $\gamma$ the circle $|z|=2$ traversed once.

**Step 1.** Zeros inside: $z=0$ of order $3$ and $z=1$ of order $1$, so $N=3+1=4$.

**Step 2.** Poles: none, so $P=0$.

**Step 3.** Therefore $\frac{1}{2\pi i}\oint_\gamma f'/f\,dz=4$.

**Answer.** The winding number of $f\circ\gamma$ about $0$ is $4$, and the integral equals $8\pi i$.

**Check.** On $|z|=2$ the term $z^3$ dominates and contributes winding $3$; the factor $z-1$ has one zero inside and contributes $1$; the sum is $4$, matching.

### Common mistake

Zeros and poles outside the contour do not count, and a zero on the contour makes the integral improper. For $f(z)=z-1$ integrated over $|z|=1$ the formula needs no zeros inside and predicts $0$; applying it as if $z=1$ counted would give $1$, which is wrong because $z=1$ lies on the contour where $f$ vanishes.
