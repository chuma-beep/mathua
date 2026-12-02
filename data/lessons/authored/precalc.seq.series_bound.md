# Bounds on series remainders

A convergent series can be approximated by a partial sum, and the error is bounded by the size of the remaining tail. For geometric series the tail has a closed form.

## The tail

The remainder after n terms is the sum of all later terms. For a geometric series it is the first omitted term divided by one minus the ratio.

## Bounding the error

Taking the absolute value of the tail gives an upper bound on the error of the partial sum, provided the ratio has absolute value below one.

## Choosing n

Set the bound below a target error and solve the resulting inequality for n, then round up because the term count is an integer.

To check your understanding, identify the first omitted term, take the absolute value and set the target.

A bound is a guarantee, so a smaller computed error does not weaken it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (geometric remainder bound)

If $a_k=a r^k$ with $|r|<1$, then the tail after $N$ terms satisfies
$$ \left|\sum_{k=N+1}^{\infty}a r^k\right|\le \frac{a r^{N+1}}{1-r}. $$
Equivalently, the error of the partial sum is bounded by the first omitted term divided by $1-r$.

## Proof

The tail is a geometric series with first term $a r^{N+1}$ and ratio $r$, so its exact value is $\dfrac{a r^{N+1}}{1-r}$ when $a>0$ and $r>0$; in general take absolute values and use $\sum_{k\ge N+1}|a||r|^k=\dfrac{|a||r|^{N+1}}{1-|r|}$, then bound $1-|r|\ge 1-r$ when $0\le r<1$.

## Worked example

Bound the error of $\sum_{k=0}^{5}\left(\tfrac12\right)^k$ against the infinite sum.

**Step 1.** First omitted term is $\left(\tfrac12\right)^6=\dfrac{1}{64}$.

**Step 2.** The bound is $\dfrac{1/64}{1-1/2}=\dfrac{1}{32}\approx0.03125$.

**Step 3.** Exact tail: the infinite sum is $\dfrac{1}{1-1/2}=2$ and the partial sum is $\dfrac{1-(1/2)^6}{1/2}=2-\dfrac{1}{32}=1.96875$.

**Answer.** The error is exactly $\dfrac{1}{32}$, matching the bound.

**Check.** Adding the next term $\left(\tfrac12\right)^6=\dfrac1{64}$ moves the partial sum to $2-\dfrac1{64}$, so the remaining error is halved, as a ratio-$1/2$ tail demands.

### Common mistake

Using the first omitted term alone as the bound (here $\frac{1}{64}$), which is too small by the factor $\frac{1}{1-r}=2$.
