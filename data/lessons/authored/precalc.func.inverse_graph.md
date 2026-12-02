# Reflecting graphs to invert them

The graph of an inverse function is the reflection of the original graph across the line y = x. Input and output trade places at every point.

## Swapping coordinates

A point (a, b) on the graph of f becomes (b, a) on the graph of its inverse, provided the inverse exists.

## Reflection

Reflecting across y = x turns a rising curve into a rising curve and swaps horizontal and vertical features, so asymptotes trade orientation.

## Restricting the domain

A function that is not one-to-one on its whole domain needs a restriction before an inverse graph can be drawn.

To check your understanding, swap x and y, draw the mirror line and test one-to-one.

The reflection is a geometric statement of the algebraic rule that composition returns the input.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (inverse graphs are mirror images in $y=x$)

If $f$ is one-to-one with inverse $f^{-1}$, then $(a,b)$ lies on the graph of $f$ exactly when $(b,a)$ lies on the graph of $f^{-1}$. Consequently the two graphs are reflections of each other across the line $y=x$.

## Proof

$(a,b)$ on the graph of $f$ means $f(a)=b$. Applying $f^{-1}$ to both sides gives $a=f^{-1}(b)$, which says $(b,a)$ is on the graph of $f^{-1}$. The converse is the same argument read backwards. Reflection in $y=x$ is the map $(x,y)\mapsto(y,x)$, so the two point sets are mirror images.

## Worked example

**Step 1.** Take $f(x)=2x+3$ and the point $(1,5)$.

**Step 2.** Solve for the inverse: $y=2x+3$ gives $x=(y-3)/2$.

**Step 3.** Swap the coordinates of the known point: $(5,1)$.

**Step 4.** Verify on the inverse: $f^{-1}(5)=(5-3)/2=1$.

**Answer.** The point $(5,1)$ lies on the graph of $f^{-1}$.

**Check.** Both points are equidistant from the line $y=x$, as a reflection requires.

### Common mistake

Reflecting across the $x$-axis. That produces $-f(x)$, not the inverse; the inverse interchange swaps the roles of input and output, which is a reflection in $y=x$.
