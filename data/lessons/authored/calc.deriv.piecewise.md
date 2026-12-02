# Derivatives of piecewise functions

A piecewise function can have a derivative on each piece, but differentiability at the join requires more than matching slopes.

## One-sided derivatives

Differentiate each branch separately. The left-hand derivative at the join uses the left branch, and the right-hand derivative uses the right branch.

A corner appears when the one-sided derivatives differ. The function is continuous there but not differentiable.

A jump can occur even when the slopes are equal, so check the values separately.

## Differentiability at the join

Differentiability requires continuity first. The two branch values at the join must agree.

Then the two one-sided derivatives must also agree. Matching slopes alone is not enough if the graph has a jump.

Both conditions are local to the join, so the rest of each branch can be differentiated normally.

## Choosing a parameter

A parameter in one branch can be chosen to make the slopes match. Solve the derivative equality at the join.

After finding the parameter, verify continuity as well. A slope match without a value match still fails.

Two parameters may be needed when both the value and the slope are free.

## Theorem (Differentiability at a join)

Let \(f\) equal a differentiable function \(g\) on \((c-\delta,c]\) and a differentiable function \(h\) on \([c,c+\delta)\). Then \(f\) is differentiable at \(c\) exactly when
\[
g(c)=h(c)\quad\text{and}\quad g'(c)=h'(c).
\]
When both hold, \(f'(c)=g'(c)=h'(c)\).

## Proof

Continuity at \(c\) requires \(g(c)=h(c)\). Assume it holds. The left difference quotient tends to \(g'(c)\) and the right quotient to \(h'(c)\):
\[
\lim_{x\to c^-}\frac{f(x)-f(c)}{x-c}=g'(c),\qquad
\lim_{x\to c^+}\frac{f(x)-f(c)}{x-c}=h'(c).
\]
The two-sided limit exists exactly when the one-sided limits agree, which is \(g'(c)=h'(c)\).

## Worked example

Choose \(a\) and \(b\) so that
\[
f(x)=\begin{cases}x^2,&x\le1,\\ ax+b,&x>1\end{cases}
\]
is differentiable at \(1\). Continuity gives \(1=a+b\). The left derivative at \(1\) is \(2x|_{x=1}=2\), and the right derivative is \(a\), so \(a=2\). Then \(b=1-2=-1\).

**Answer.** \(a=2\) and \(b=-1\), so the second piece is \(2x-1\).

**Check.** At \(x=1\) both pieces give \(1\). For \(x\) just above \(1\), \(2x-1\) has slope \(2\), matching the slope \(2x\) of \(x^2\) at \(1\).

### Common mistake

Matching only the values gives continuity but leaves a corner, for example \(a=1\) and \(b=0\). Matching only the slopes gives a jump, for example \(a=2\) and \(b=3\). Both conditions are needed for differentiability.
