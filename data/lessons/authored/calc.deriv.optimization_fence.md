# Optimization: fencing

A fencing problem fixes the amount of fence and asks for the largest enclosed area. The constraint reduces the problem to one variable.

## Writing the constraint

A pen against a river needs fence on three sides. If the two perpendicular sides have length \(x\), the parallel side has length \(P-2x\).

The constraint is the total fence length. It eliminates one variable from the area formula.

The river side is free, which is why only three sides appear.

## The area function

The area is \(A=x(P-2x)\). It is a downward parabola in \(x\).

The maximum occurs at the vertex, where the derivative is zero.

The endpoints of the feasible interval give zero area, so the vertex is the maximum.

## The optimal dimensions

Differentiating gives \(P-4x=0\), so \(x=P/4\). The parallel side is \(P/2\).

The optimal pen is twice as long as it is wide in the perpendicular direction. The maximum area is \(P^2/8\).

Doubling the available fence quadruples the maximum area, which is a useful sanity check.

## Theorem (Fencing against a straight boundary)

A rectangular pen uses a straight river as one side and \(L\) metres of fence for the other three sides. Its maximum area is
\[
A_{\max}=\frac{L^2}{8},
\]
attained when the two sides perpendicular to the river have length \(L/4\) and the side parallel to the river has length \(L/2\).

## Proof

Let \(x\) be the length of each side perpendicular to the river and \(y\) the side parallel to it. The fence constraint is \(2x+y=L\), so \(y=L-2x\) and
\[
A(x)=x(L-2x)=Lx-2x^2,\qquad 0<x<L/2.
\]
Then \(A'(x)=L-4x\), which vanishes at \(x=L/4\), and \(A''=-4<0\). The value is
\[
A(L/4)=\frac{L}{4}\left(L-\frac{L}{2}\right)=\frac{L^2}{8}.
\]
The endpoints give area zero, so this interior critical point is the maximum.

## Worked example

With \(L=100\) m, the optimal pen has \(x=25\) m and \(y=50\) m, with area \(1250\ \text{m}^2\).

**Answer.** \(x=25\) m, \(y=50\) m and \(A_{\max}=1250\ \text{m}^2\).

**Check.** The constraint uses three sides: \(2(25)+50=100\). The area \(25\cdot50=1250\) exceeds the square pen using three sides of \(100/3\approx33.3\) m, whose area is \(10000/9\approx1111\).

### Common mistake

Using the four-sided perimeter formula \(2x+2y=L\) ignores the river and gives the wrong optimum. Another error is to set \(A'=0\) without checking the endpoints or the sign of \(A''\), which here is needed to distinguish a maximum from a minimum.
