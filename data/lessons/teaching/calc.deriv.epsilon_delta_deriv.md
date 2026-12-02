# The Derivative as a Limit

**Epsilon-delta derivative:** the precise statement that a difference quotient tends to the derivative, which controls the difference quotient rather than the function values.

## The precise statement

The derivative of a function at a point is defined as the limit of the difference quotient, and writing that limit in epsilon-delta form controls the quotient. For every positive tolerance there must be a positive distance such that any input within that distance of the point, but not equal to it, makes the difference quotient within the tolerance of the derivative. The exclusion of the point itself is essential, because the quotient is undefined there. This is the same quantifier structure as the limit of a function, applied to the quotient rather than to the function.

## What differentiability gives

Differentiability at a point implies continuity there. The difference quotient stays near a finite number, so the change in the function is that number times the change in the input plus a small error, and as the input approaches the point the whole change tends to zero. The converse fails, and the absolute value at zero is the standard counterexample. The derivative can also fail to be continuous even where it exists, so continuity of the function is a strictly weaker property than differentiability.

## One-sided and two-sided limits

The derivative is defined by a two-sided limit, so a corner, where the one-sided slopes disagree, has no derivative even though both one-sided derivatives exist. A vertical tangent has infinite one-sided slopes and is likewise not differentiable. The epsilon-delta definition makes these failures precise: at a corner no single number can be within tolerance of the quotient from both sides at once. Recognising the two-sided requirement is what separates a derivative from the one-sided rates that appear in piecewise problems.

## Theorem (The epsilon-delta definition of the derivative)

A function \(f\) is differentiable at \(a\) with derivative \(L\) when for every \(\varepsilon>0\) there is \(\delta>0\) such that
\[
0<|h|<\delta \implies \left|\frac{f(a+h)-f(a)}{h}-L\right|<\varepsilon .
\]
Equivalently,
\[
|f(a+h)-f(a)-Lh|\le \varepsilon|h|
\]
for all sufficiently small \(h\). The number \(L\), when it exists, is unique.

## Proof

The two formulations are the same inequality multiplied by \(|h|\), so only uniqueness needs an argument. Suppose \(L\) and \(M\) both satisfy the condition. For any \(\varepsilon>0\) and small enough \(h\),
\[
|L-M|\,|h|\le |f(a+h)-f(a)-Lh|+|f(a+h)-f(a)-Mh|\le 2\varepsilon|h|.
\]
Dividing by \(|h|\) gives \(|L-M|\le 2\varepsilon\) for every \(\varepsilon>0\), hence \(L=M\).

## Worked example

Take \(f(x)=x^2\) at \(a=3\) and \(L=6\). For \(|h|<1\),
\[
|(3+h)^2-9-6h|=h^2\le |h|.
\]
Given \(\varepsilon=0.01\), the choice \(\delta=0.001\) gives \(h^2\le 0.001|h|<0.01|h|\) whenever \(0<|h|<0.001\).

**Answer.** \(\delta=0.001\) works for \(\varepsilon=0.01\); generally \(\delta=\min(1,\varepsilon)\) works at this point.

**Check.** With \(h=0.0005\) the error is \(h^2=2.5\times 10^{-7}\), which is below \(0.01|h|=5\times 10^{-6}\).

### Common mistake

The epsilon-delta condition for the derivative is strictly stronger than continuity: continuity controls \(|f(a+h)-f(a)|\), while differentiability controls the deviation from a line. The function \(|x|\) is continuous at \(0\) and fails the derivative condition there. Another error is to let \(\delta\) depend on \(h\); it may depend on \(\varepsilon\) and \(a\) only.
