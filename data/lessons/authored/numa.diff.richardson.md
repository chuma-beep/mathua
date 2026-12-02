# Richardson extrapolation

Richardson extrapolation combines two approximations with different step sizes to cancel the leading error term.

## The error expansion

If an approximation has error \(O(h^2)\), halving the step reduces the error by a factor of four. The leading errors at \(h\) and \(h/2\) are proportional.

The two approximations share the same limit, so a weighted difference can cancel the \(h^2\) term.

The cancellation works term by term in the error expansion.

## The extrapolation formula

For second-order error, the extrapolated value is \((4D(h/2)-D(h))/3\). The weights 4/3 and -1/3 cancel the leading term.

The result is fourth-order accurate when the original method is second-order and the error expansion is smooth.

The formula uses the ratio of the error factors, not the values themselves.

## Higher order and cautions

For an error of order \(h^p\), the correction factor is \(2^p\). Higher-order extrapolation needs more approximations.

Extrapolation assumes a regular error expansion. Near a singularity or with noisy data, it can make the estimate worse.

Two levels of extrapolation are common, but each additional level needs another step size.

## Theorem (Richardson extrapolation of difference formulas)

If $D(h)=f'(x)+c_1h^2+c_2h^4+\cdots$ for a symmetric difference, then
$$D\!\left(\frac h2\right)+\frac{D(h/2)-D(h)}{3}=f'(x)+O(h^4).$$

## Proof

The error expansion of the central difference contains only even powers because the formula is odd in $h$ while $f'$ is its symmetric part. Substituting $h/2$ multiplies the $h^2$ term by $1/4$, so combining $\frac{4D(h/2)-D(h)}{3}$ cancels it; written in the stated form the correction is $(D(h/2)-D(h))/3$. The next surviving term is $h^4$, giving the order claimed.

## Worked example

**Step 1.** For $\sin$ at $\pi/4$: $D(0.1)=0.705929$ and $D(0.05)=0.706812$.
**Step 2.** The extrapolated value is $0.706812+(0.706812-0.705929)/3=0.7071064$.
**Step 3.** The error falls from $2.946\times10^{-4}$ to $1.5\times10^{-7}$.

**Answer.** $0.7071064$, error $1.5\times10^{-7}$.

**Check.** The improvement is roughly two thousandfold, far beyond the factor 16 because the $h^4$ coefficient of $\sin$ is small; at $h=0.1$ the $h^2$ term still dominates, which is why the extrapolation is so effective.

### Common mistake

extrapolating a forward difference with the factor $3$; the expansion then has an $h$ term and the cancellation fails.
