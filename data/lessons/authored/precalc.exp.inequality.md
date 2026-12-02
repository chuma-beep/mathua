# Exponential inequalities

An exponential inequality compares powers and is solved by matching bases or taking logarithms. The direction of the inequality depends on whether the base is above or below one.

## Matching bases

Rewrite both sides with the same base. If the base exceeds one the inequality keeps its direction; if it lies between zero and one the direction reverses.

## Logarithms

Taking a logarithm of both sides is valid because logarithms are increasing. A base smaller than one needs the reversal rule applied explicitly.

## Integer solutions

When the variable counts discrete steps, solve the real inequality first and then round in the direction the inequality requires.

To check your understanding, rewrite both sides, take the log and solve over the reals.

Check the base before trusting the direction of the inequality sign.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (exponential inequalities follow monotonicity)

For $a>1$, $a^{u}<a^{v}\iff u<v$. For $0<a<1$, the inequality reverses: $a^{u}<a^{v}\iff u>v$.

## Proof

If $a>1$ then $x\mapsto a^{x}=e^{x\ln a}$ has positive derivative $\ln a$, so it is strictly increasing; applying the increasing function to both sides preserves the order. If $0<a<1$ then $\ln a<0$ and the function is strictly decreasing, which reverses the order.

## Worked example

**Step 1.** $2^{3x-1}<32=2^{5}$ with base $2>1$ gives $3x-1<5$, so $x<2$.

**Step 2.** $\left(\tfrac12\right)^{x+1}\le 4=2^{2}$: rewrite as $2^{-(x+1)}\le2^{2}$, giving $-(x+1)\le2$, so $x\ge-3$.

**Step 3.** $e^{x^{2}-4}>1=e^{0}$ gives $x^{2}-4>0$, so $|x|>2$.

**Answer.** $x<2$; $x\ge-3$; $|x|>2$.

**Check.** In Step 2 take $x=-3$: $(1/2)^{-2}=4$, which is the boundary, so the closed inequality is right. Take $x=-4$: $(1/2)^{-3}=8>4$, violating it, as predicted.

### Common mistake

Dividing through by a power with base below 1 and keeping the inequality direction. For $0.5^{x}<0.25$ the answer is $x>2$, not $x<2$.

## Theorem (a sum of exponentials compares by its dominant term)

For $a>b>0$ and $x\to+\infty$, $a^{x}+b^{x}$ lies between $a^{x}$ and $2a^{x}$, so it is asymptotic to $a^{x}$; as $x\to-\infty$ it is asymptotic to $b^{x}$.
