# Vertex form by completing the square

Vertex form writes a quadratic as \(y=(x-h)^2+k\), which displays the vertex \((h,k)\) directly. Converting from \(y=x^2+bx+c\) is completing the square, and it is a rewriting rather than a new equation.

## Complete the square

Take half of the \(x\)-coefficient and square it. For \(x^2+bx\),

\[
x^2+bx=\left(x+\frac{b}{2}\right)^2-\frac{b^2}{4}.
\]

Adding the square and subtracting it changes nothing, so the expression keeps its value. With the quadratic monic, the coefficient of \(x^2\) is one, and the completed square always has the form \((x-h)^2\).

## Read off the vertex

The value inside the square is \(h=-\frac{b}{2}\). The constant left outside is \(k=c-\frac{b^2}{4}\). In symbols,

\[
x^2+bx+c=(x-h)^2+k.
\]

The vertex is \((h,k)\), and because the leading coefficient is positive it is the minimum. The axis of symmetry is the vertical line \(x=h\), which is a useful check on the sign of \(h\).

## Check by expanding

Expand \((x-h)^2+k\) and compare coefficients. The \(x\)-coefficient must be \(-2h\), and the constant must be \(h^2+k\). If either fails, the sign of \(h\) or the adjustment to \(k\) is wrong.

The pair is entered as \(h\) first and \(k\) second, in that order, separated by a comma. The vertex itself is a point, but the question asks for the two numbers.

## Theorem (vertex form reads the maximum or minimum directly)

The form $y=a(x-h)^2+k$ has vertex $(h,k)$; it opens upward when $a>0$ with minimum $k$, and downward when $a<0$ with maximum $k$.

## Proof

Since $(x-h)^2\ge0$ with equality only at $x=h$, the term $a(x-h)^2$ is nonnegative or nonpositive according to the sign of $a$; hence $k$ is the extreme value, attained only at $h$.

## Worked example

**Step 1.** Convert $y=2x^2-8x+3$: factor 2 from the first two terms, $2(x^2-4x)+3$.
**Step 2.** Complete: $2(x-2)^2-8+3=2(x-2)^2-5$.
**Step 3.** Vertex $(2,-5)$, minimum $-5$.

**Answer.** $y=2(x-2)^2-5$ with minimum $-5$ at $x=2$.

**Check.** At $x=2$: $2(4)-16+3=-5$.

### Common mistake

reading the vertex as $(h,-k)$ or forgetting that the $k$ absorbs the completed-square correction.
