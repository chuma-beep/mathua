# Transformations of Sinusoidal Graphs

**Sinusoidal transformation:** the effect of the four parameters in a scaled, shifted sine or cosine, which set the amplitude, the period, the phase shift and the vertical shift.

## The four parameters

A sinusoidal graph is written with a coefficient in front, a coefficient inside the angle, a constant subtracted inside the angle and a constant added outside. The outside coefficient sets the amplitude, the absolute value of the height above the midline. The inside coefficient sets the period, 360 degrees divided by its absolute value. The inside constant sets the phase shift, the horizontal displacement, and the outside constant sets the vertical shift of the midline.

## Order of application

Transformations are applied in a fixed order: the inside operations act on the input first, compressing and shifting it horizontally, then the outside coefficient stretches the result vertically, and the outside constant moves it up or down. Because the horizontal shift is inside the coefficient, a graph described as a shift of c actually moves by c divided by the inside coefficient. Reading the shift correctly requires factoring the inside coefficient out of the angle first.

## Recovering an equation from a graph

From a graph, the amplitude is half the distance between a maximum and a minimum, the midline is their average, the period is the distance between corresponding points, and the phase shift is where a chosen feature sits relative to the origin. The inside coefficient follows from the period, and the outside coefficient from the amplitude and the midline. A sine and a cosine describe the same graph with different phase shifts, which is why more than one correct equation exists.

## Theorem (Order of graph transformations)

For $y = A f(B(x - C)) + D$, the graph of $f$ is compressed horizontally by $B$, shifted by $C$, stretched vertically by $A$ and shifted by $D$. Horizontal operations act on the argument and therefore reverse their apparent order.

## Proof

Evaluate the composed function: a point $x$ reaches $f$ only after the inner map $x \mapsto B(x - C)$, so horizontal scaling acts first in the argument and the translation is applied to $x$ before scaling by $B$. Vertical operations act on the output, so scaling precedes the shift. Writing the expression in the nested form exposes the order uniquely.

## Worked example

Transform $y = \sin x$ into $y = 2\sin(3x - \pi) - 1$.

**Step 1.** Write $3x - \pi = 3(x - \pi/3)$: shift right by $\pi/3$ after compressing by $3$.

**Step 2.** Apply amplitude $2$ and vertical shift $-1$.

**Step 3.** The period becomes $2\pi/3$ and the range $[-3, 1]$.

**Answer.** The graph is compressed by $3$, shifted right $\pi/3$, stretched by $2$, shifted down $1$.

**Check.** The first zero moves from $0$ to $\pi/3$, and the maximum becomes $2 - 1 = 1$, both consistent.

### Counterexample

Reading left to right as the order of operations is wrong for the horizontal part. Applying the shift $\pi$ before the compression by $3$ would put the zero at $\pi$, three times too far. The argument must be factored before the shift is read off, and skipping that step is the standard transformation error.
