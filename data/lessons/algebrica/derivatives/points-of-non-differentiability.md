> Content sourced from [Algebrica](https://algebrica.org/points-of-non-differentiability/), CC BY-NC 4.0

## What are non differentiable points

In the entry on [derivatives](<../derivatives>), we saw that if a function \( f(x) \) is differentiable at a point \( c \), then the function is [continuous](<../continuous-functions/>) at that point. However, there are cases where a function is continuous at \( c \) but not differentiable. More generally, the **non-differentiable points** of a function \( f(x) \) occur when:

  * The right-hand and left-hand [limits](<../limits/>) of the [difference quotient](<../difference-quotient>) exist and are finite but are not equal. \[f_{-}' \left( c \right) \neq f_{+}' \left( c \right)\]

  * The limit of the difference quotient is infinite.


These points are categorized into three main types, which we will discuss below.

## Inflection point with vertical tangent

An **inflection point** is a point where the concavity of a function changes. In this case, we have a point of non-differentiability \( c \) of the function, which results in an [inflection point](https://algebrica.org/maximum-minimum-and-inflection-points/) with a tangent parallel to the \( y \)-axis (a vertical tangent). At such a point, the following occurs:

![](/diagrams/algebrica/non-differentiable-points-1.png)

This behavior indicates that the slope of the tangent becomes vertical at \( x = c \) while the function may change concavity around this point. In the case shown in the figure, we have \[f_{-}' \left (c \right) = f_{+}' \left(c \right) = +\infty \]

If the curve were reflected across the y-axis, we would have \[f_{-}' \left (c \right) = f_{+}' \left(c \right) = -\infty \]

## Cusps

In the case of **cusps** , the right-hand and left-hand limits are infinite and have opposite signs.

![](/diagrams/algebrica/non-differentiable-points-2.png)

In the case shown in the figure, we have: \[f_{-}' \left( c \right) = -\infty \quad \text{and} \quad f_{+}' \left( c \right) = +\infty \]

If the cusp were facing upwards instead of downwards, we would have: \[f_{-}' \left( c \right) = +\infty \quad \text{and} \quad f_{+}' \left( c \right) = -\infty \]

## Corners

A **corner** occurs when the left-hand derivative and the right-hand derivative exist but are not equal. In the case of corners points, there are two tangents to the graph at the same point, and they are different from each other.

![](/diagrams/algebrica/non-differentiable-points-3.png)

In this case we have:

\[f_{-}' \left (c \right) \neq f_{+}' \left(c \right) \]

How can we verify the differentiability of a function without relying on the limit of its difference quotient?

In general, let \( f(x) \) be a function continuous on an interval ([a,b]) and differentiable on that interval, except possibly at the point \( x_0 \in [a,b] \). If the limits \(\lim_{x \to x_0^-} f'(x) \) and \( \lim_{x \to x_0^+} f'(x)\) exist, then:

\[f_{-}' (x_o) = \lim_{x \to x_0^-} f'(x) \quad \text{and} \quad f_{+}' (x_o) = \lim_{x \to x_0^+} f'(x) \]

if \( \underset{x \to x_0^-}{\lim} f{\prime}(x) = \underset{x \to x_0^+}{\lim} f{\prime}(x) = \ell\), with \(\ell \in \mathbb{R}\) then the function is differentiable at \(x_0\), and it follows that \(f'(x_0) = \ell\).

## Theorem (Classifying points of non-differentiability)

If \(f\) is differentiable at \(a\), then \(f\) is continuous at \(a\). The converse fails, and the standard failures are:
a corner, where the one-sided derivatives exist and differ, as with \(|x|\) at \(0\);
a cusp, where the one-sided derivatives are infinite with opposite signs, as with \(x^{2/3}\) at \(0\);
a vertical tangent, where both one-sided derivatives are infinite with the same sign, as with \(x^{1/3}\) at \(0\);
a jump, where \(f\) is not continuous, as with the floor function at an integer.

## Proof

Differentiability at \(a\) gives
\[
f(a+h)-f(a)=\frac{f(a+h)-f(a)}{h}\,h\to f'(a)\cdot 0=0,
\]
so \(f\) is continuous at \(a\). For \(|x|\) the one-sided quotients at \(0\) are \(1\) and \(-1\), which differ. For \(x^{2/3}\) the quotient is \(h^{-1/3}\), which tends to \(+\infty\) from the right and \(-\infty\) from the left. For \(x^{1/3}\) the quotient is \(h^{-2/3}\), which tends to \(+\infty\) from both sides. The floor function jumps by \(1\) at each integer.

## Worked example

Examine \(f(x)=x^{2/3}\) at \(0\). The difference quotient is
\[
\frac{h^{2/3}-0}{h}=h^{-1/3},
\]
which tends to \(+\infty\) as \(h\to0^+\) and to \(-\infty\) as \(h\to0^-\). Both one-sided derivatives are infinite and their signs differ.

**Answer.** \(f\) has a cusp at \(0\): it is continuous there, and the two one-sided derivatives are infinite with opposite signs.

**Check.** The graph of \(x^{2/3}\) is symmetric about the vertical axis and has a sharp downward point at the origin, which matches the sign change of the infinite slopes.

### Common mistake

Continuity does not imply differentiability. A function can be continuous with a corner, a cusp or a vertical tangent. It is also wrong to call a vertical tangent a derivative: the derivative must be a finite number, and an infinite slope only describes the shape of the graph.
