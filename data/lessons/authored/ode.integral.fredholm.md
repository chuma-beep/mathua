# Fredholm integral equations

A Fredholm equation has fixed limits. A separable kernel reduces it to a finite linear system.

## Identify the kernel

The kernel K of x and t multiplies the unknown inside the integral. A separable kernel is a finite sum of products of a function of x and a function of t. The limits are fixed constants.

## Reduce a separable kernel

When the kernel is a product, the integral becomes a finite sum of moments of the unknown. The unknown appears outside and inside the same moments. This gives a linear system for those moments.

## Evaluate the resolvent

The resolvent is the inverse of the operator that defines the equation. For a separable kernel it is a finite matrix inverse. The solution is the resolvent applied to the forcing term.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Fredholm equations and the resolvent series)

The Fredholm equation $y(x)=f(x)+\lambda\int_a^bK(x,s)y(s)\,ds$ has a unique solution for $|\lambda|$ small, namely $y=(I-\lambda K)^{-1}f=\sum_{n\ge0}\lambda^nK^nf$, converging in the sup norm when $|\lambda|(b-a)\|K\|_\infty<1$.

## Proof

The operator $T=\lambda K$ satisfies $\|T\|\le|\lambda|(b-a)\|K\|_\infty<1$, so the Neumann series $\sum T^n$ converges in operator norm and its sum is $(I-T)^{-1}$ by the geometric identity $(I-T)(I+T+\cdots+T^N)=I-T^{N+1}\to I$. Applying it to $f$ gives the stated series, and uniqueness follows because a solution of the homogeneous equation has $\|y\|\le\|T\|\|y\|$, forcing $y=0$.

## Worked example

Solve $y(x)=1+\lambda\int_0^1xy(s)\,ds$ with $\lambda=1/2$.

**Step 1.** The integral is a constant: $\int_0^1y(s)ds=c$, so $y=1+\lambda cx$.

**Step 2.** Then $c=\int_0^1(1+\lambda cx)dx=1+\lambda c/2$, so $c=1/(1-\lambda/2)=4/3$ at $\lambda=1/2$.

**Step 3.** Hence $y=1+\lambda cx$ with $\lambda c=\tfrac12\cdot\tfrac43=\tfrac23$, so $y=1+\tfrac{2x}{3}$.

**Answer.** $y=1+\frac{2x}{3}$: the kernel is separable, so the equation reduces to one scalar unknown.

**Check.** $\int_0^1y\,dx=1+\tfrac13=\tfrac43=c$, matching the value used, and $y(0)=1$.

### Common mistake

Treating the unknown inside the integral as a constant before checking that the kernel allows it; a separable kernel justifies it, a general one does not.
