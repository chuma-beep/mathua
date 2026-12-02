# Fixed-Point Iteration

**Fixed-point iteration:** rewrite the equation as $x = g(x)$ and generate the sequence $x_{k+1} = g(x_k)$, which converges to a fixed point when the slope of $g$ is small enough.

## Turning a root into a fixed point

Any equation can be rearranged into the form x equals some function of x, and a value that equals its own image is a fixed point. Iterating the function from a starting guess walks toward such a value. The rearrangement matters: the same root can be reached by a convergent rearrangement or missed by a divergent one.

## Worked: a geometric iteration

With $g(x) = 1 + x/2$ and a starting value of zero, the iterates are one, one and a half, and one and three quarters. Each step halves the distance to the fixed point, which is two, so the iteration converges steadily. The slope of the right-hand side is one half, and its small size is what drives the convergence.

## The contraction condition

The iteration converges when the absolute slope of the right-hand side is less than one near the fixed point, because each step shrinks the error by that factor. A slope close to one gives slow convergence and a slope above one in absolute value causes divergence. Finding a rearrangement whose slope is small is the practical art of the method.

## Theorem (contraction mapping fixed points)

If $g$ maps $[a,b]$ into itself and $|g'(x)|\le L<1$ there, then $g$ has a unique fixed point in $[a,b]$ and the iteration $x_{k+1}=g(x_k)$ converges to it from any start, with $|x_k-x^*|\le L^k|x_0-x^*|$.

## Proof

The mean value theorem gives $|g(x)-g(y)|\le L|x-y|$, so $g$ is a contraction and the sequence is Cauchy: $|x_{k+1}-x_k|\le L^k|x_1-x_0|$ and the geometric series bounds the tail. The limit is a fixed point by continuity, and uniqueness follows because two fixed points would be at distance at most $L$ times their distance.

## Worked example

Solve $x=\cos x$ starting at $x_0=1$.
**Step 1.** $|g'|=|\sin x|\le0.8415<1$ on $[0,1]$, so the iteration converges.
**Step 2.** $x_1=0.5403$, $x_2=0.8576$, $x_3=0.6543$, $x_4=0.7935$.
**Step 3.** The contraction factor predicts about $0.84$ per step, so three decimals need about $\log(10^{-3})/\log(0.84)=40$ steps.

**Answer.** $x^*=0.7391$, contraction factor about $0.67$ near the fixed point.

**Check.** $\cos(0.7391)=0.7391$ to four decimals, and the iterates above approach it monotonically in pairs.

### Common mistake

Iterating when $|g'|>1$, as for $x=2x-1$ at $x=1$, where the iteration diverges despite having a fixed point.
