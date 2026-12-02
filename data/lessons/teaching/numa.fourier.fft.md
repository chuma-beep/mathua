# The Fast Fourier Transform

## Roots of Unity

The discrete Fourier transform evaluates a polynomial at the complex roots of unity. Those roots have special symmetry: squaring a root gives another root of half the order.

The symmetry allows a transform of length n to be split into two transforms of length n/2. One handles the even-indexed samples and the other handles the odd-indexed samples.

The split is repeated recursively until the transforms have length one. At that point the transform is just the sample itself, and the results are combined on the way back up.

## Divide and Conquer

The combining step multiplies the odd transform by a twiddle factor and then adds or subtracts the two halves. This is the butterfly operation.

Each stage of the recursion performs n/2 butterflies. The total number of stages is the base-two logarithm of n, so the work is n log n instead of n squared.

The transform is inverted by reversing the sign of the exponent and dividing by n. The same butterfly structure serves both directions.

## Counting Operations

A direct transform of length n needs about n squared complex multiplications. The fast transform reduces that to about n log base two of n multiplications plus a similar number of additions.

For a length of one thousand twenty-four the saving is roughly a factor of one hundred. This is why the fast transform made spectral methods and digital signal processing practical.

The transform is usually implemented iteratively with a bit-reversal permutation at the start. The iterative form avoids recursion overhead and uses the same small butterfly routine at every stage.

## Theorem (the radix-2 FFT costs N log N)

Splitting the sum into even and odd indices,
$$X_k=E_k+\omega^kO_k,\qquad X_{k+N/2}=E_k-\omega^kO_k,$$
reduces a length-$N$ transform to two of length $N/2$, so the total cost is $O(N\log_2N)$ instead of $O(N^2)$.

## Proof

The even-indexed terms form a length-$N/2$ transform evaluated at $\omega^2$, and the odd ones another, because $\omega^{2kn}$ has period $N/2$. For $k<N/2$ the two halves add with the twiddle factor $\omega^k$; for $k+N/2$ the factor is $-\omega^k$ since $\omega^{N/2}=-1$ and the sub-transforms repeat. Recursing gives $T(N)=2T(N/2)+O(N)$, whose solution is $N\log_2N$.

## Worked example

**Step 1.** Compare $N=1024$: direct evaluation needs $N^2=1{,}048{,}576$ complex multiplications.
**Step 2.** The FFT needs $\frac N2\log_2N=512\cdot10=5120$ butterflies.
**Step 3.** The ratio is 205.

**Answer.** $5120$ butterflies against $1\,048\,576$ products, a factor of 205.

**Check.** At $N=2048$ the FFT cost is $11264$, slightly more than double, while the direct cost quadruples to $4\,194\,304$.

### Common mistake

applying the radix-2 recursion to a length that is not a power of two; the split does not close and padding or a mixed-radix variant is needed.
