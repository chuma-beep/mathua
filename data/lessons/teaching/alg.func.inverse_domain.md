# Domain and Range of an Inverse Function

**Inverse function:** the function that undoes another one, sending each output back to the input that produced it; it exists only when distinct inputs give distinct outputs.

## Swapping domain and range

An inverse function reverses the direction of the original: every value in the range of the original becomes an input of the inverse, and every value in the domain of the original becomes an output. The domain of the inverse is therefore the range of the original, and the range of the inverse is the domain of the original. Reading the restriction this way is why a function with range limited to a small interval has an inverse with a small domain.

## One-to-one and how to fix it

An inverse can only exist when the original is one-to-one, so that each output came from exactly one input. A function that fails this test on its natural domain can often be repaired by restricting the domain until it passes, which is what the square-root branch of a parabola does. The restriction is not a technicality: it is the choice of which input to send each output back to.

## Reading a graph

On a graph the inverse is the mirror image across the diagonal line where the coordinates are equal. A horizontal line that cuts the original twice would make the inverse assign two different inputs to one output, so a function is one-to-one exactly when no horizontal line cuts it more than once. The domain and range swap is visible in the picture as the exchange of the two axes.

## Theorem (domain and range swap under inversion)

For a one-to-one $f$ with domain $D$ and range $R$, the inverse has domain $R$ and range $D$.

## Worked example

**Step 1.** Restrict $f(x)=x^2$ to $x\ge0$ so it is one-to-one.
**Step 2.** Its range is $[0,\infty)$.
**Step 3.** The inverse is $f^{-1}(x)=\sqrt x$ with domain $[0,\infty)$ and range $[0,\infty)$; without the restriction the inverse would be a relation, not a function.

**Answer.** Domain and range both $[0,\infty)$ for the restricted square and its root.

**Check.** At $x=9$: $f(3)=9$ and $f^{-1}(9)=3$, inside both stated sets.

### Common mistake

Assuming the inverse of $x^2$ is a function on all of $\mathbb R$.
