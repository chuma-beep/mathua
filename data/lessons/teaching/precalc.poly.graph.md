# Sketching Polynomial Graphs

## End behavior

The degree controls what happens far to the left and far to the right.
An even degree sends both ends the same way.
An odd degree sends the two ends in opposite directions.

The leading term dominates once |x| is large, so the other terms cannot change the eventual direction. That is why a sketch starts from the two ends and then fills in the middle.

## Zeros and multiplicity

A zero of odd multiplicity crosses the axis.
A zero of even multiplicity touches the axis and turns back.
The multiplicity also controls how flat the graph looks at that zero.

At a zero of multiplicity one the graph passes straight through. At multiplicity two it turns, and at multiplicity three it passes through while flattening against the axis. These local shapes are the second thing to mark.

## Turning points

A polynomial of degree n has at most n - 1 turning points.
The graph can have fewer turning points than the maximum.
Combine end behavior, zeros and turning points into one sketch.

A degree n polynomial has at most n real zeros counted with multiplicity and at most n - 1 turning points. A sketch that respects those limits is consistent even when the exact heights are unknown.

## Theorem (leading term and multiplicity control the shape)

For $p(x)=a_nx^n+\cdots+a_0$ with $a_n\ne 0$, both ends of the graph rise for $a_n>0$ and $n$ even, fall for $a_n<0$ and $n$ even, and point in opposite directions when $n$ is odd. At a zero of multiplicity $m$ the graph crosses the axis for odd $m$ and touches it for even $m$.

## Proof

Dividing by $x^n$ shows $p(x)/x^n\to a_n$ as $|x|\to\infty$, so the sign of $p$ far out equals the sign of $a_nx^n$, which depends only on the parity of $n$ and the sign of $a_n$. Near a zero $r$, write $p(x)=(x-r)^mq(x)$ with $q(r)\ne 0$; the factor $(x-r)^m$ changes sign across $r$ exactly when $m$ is odd.

## Worked example

**Step 1.** Take $p(x)=-2(x-1)^2(x+3)$.

**Step 2.** Read the degree: $1+2+1=... $ more simply, the leading term is $-2x^3$, so $n=3$ and $a_n=-2$.

**Step 3.** Ends: odd degree with negative leading coefficient, so $p\to+\infty$ as $x\to-\infty$ and $p\to-\infty$ as $x\to+\infty$.

**Step 4.** Zeros: $x=1$ with multiplicity $2$ touches, $x=-3$ with multiplicity $1$ crosses.

**Answer.** The graph rises on the left, falls on the right, touches at $x=1$ and crosses at $x=-3$.

**Check.** $p(0)=-2(1)(3)=-6<0$ and $p(2)=-2(1)(5)=-10<0$, consistent with the right-hand fall.

### Common mistake

Reading the ends from the degree alone. Degree parity decides whether the two ends agree; the sign of the leading coefficient decides whether they point up or down.
