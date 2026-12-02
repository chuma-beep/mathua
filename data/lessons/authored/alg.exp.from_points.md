# Exponential functions from two points

An exponential function has the form \(y=ab^x\). Two points determine the initial value \(a\) and the growth factor \(b\).

## The growth factor

Divide the value at \(x=1\) by the value at \(x=0\) to get \(b\). More generally, divide values at consecutive integer inputs.

A growth factor above 1 means growth. A factor between 0 and 1 means decay.

## The initial value

Once \(b\) is known, substitute one point and solve for \(a\). The value at \(x=0\) is \(a\) itself when the point is available.

With points at \(x=1\) and \(x=2\), divide the later value by the earlier one to get \(b\), then divide again to get \(a\).

## Predicting a later value

Substitute the input into \(y=ab^x\). Each step multiplies by \(b\), so a value three steps ahead is \(ab^3\).

Do not add the growth factor repeatedly. Exponential change multiplies, it does not add a constant.

Doubling populations and compound interest both follow this pattern. The growth factor is the multiplier per period, not the amount added.

## Theorem (two points determine an exponential)

Given $f(x)=Ca^x$ with two data points $(x_1,y_1)$, $(x_2,y_2)$, the base is $a=\left(y_2/y_1\right)^{1/(x_2-x_1)}$ and the constant is $C=y_1a^{-x_1}$.

## Proof

Divide the two equations: $y_2/y_1=a^{x_2-x_1}$, and taking the $(x_2-x_1)$-th root gives $a$. Substituting back into either equation gives $C$. Positivity of the $y_i$ is needed for the root, which is automatic for an exponential model.

## Worked example

**Step 1.** $(0,3)$ and $(2,12)$: $a^2=4$, so $a=2$.
**Step 2.** $C=3\cdot2^0=3$.
**Step 3.** $f(x)=3\cdot2^x$.

**Answer.** $f(x)=3\cdot2^x$.

**Check.** $f(2)=3\cdot4=12$, matching the second point.

### Common mistake

taking the square root and keeping the negative base, which is not allowed for a real exponential.
