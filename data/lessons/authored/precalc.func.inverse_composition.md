# Verifying inverse functions by composition

Two functions are inverses when each composition returns the input. Composition checks the inverse relationship without solving for a formula.

## Composition in both orders

Compute f of g of x and g of f of x at a chosen input. An inverse pair returns the original input in both orders. A mismatch in either order is enough to reject the pair.

## The inverse test

For linear functions, the composition coefficients must satisfy both the constant and the slope conditions. The composition f of g has slope m n and constant m b plus c. The pair is inverse only when the product of slopes is one and the constant cancels.

## Domain restrictions

An inverse pair may be valid only on a restricted domain. The composition test still works on that domain. State the restriction before claiming the functions are inverses everywhere.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (inverses undo each other)

If $f$ is one-to-one with inverse $f^{-1}$, then $f\bigl(f^{-1}(y)\bigr)=y$ for every $y$ in the range of $f$, and $f^{-1}\bigl(f(x)\bigr)=x$ for every $x$ in the domain of $f$.

## Proof

Let $y=f(x_0)$. By definition of the inverse, $f^{-1}(y)=x_0$, so $f\bigl(f^{-1}(y)\bigr)=f(x_0)=y$. Conversely, if $x$ is in the domain and $y=f(x)$, then $f^{-1}(y)$ is the unique input mapping to $y$, which is $x$ itself, so $f^{-1}\bigl(f(x)\bigr)=x$. Uniqueness of the preimage is what makes both identities hold for all points.

## Worked example

Let $f(x)=2x+5$, so $f^{-1}(x)=\dfrac{x-5}{2}$.

**Step 1.** Compute $f^{-1}(3)=\dfrac{3-5}{2}=-1$.

**Step 2.** Feed it back: $f(-1)=2(-1)+5=3$, which is the original input.

**Step 3.** Go the other way: $f(3)=11$, then $f^{-1}(11)=\dfrac{11-5}{2}=3$.

**Step 4.** Confirm the general identity: $f\bigl(f^{-1}(x)\bigr)=2\cdot\dfrac{x-5}{2}+5=x$.

**Answer.** Both composite orders return the starting value, as the theorem requires.

**Check.** A second point, $x=0$: $f(0)=5$ and $f^{-1}(5)=0$, so the round trip closes again.

### Common mistake

Writing $f^{-1}(x)=\dfrac{1}{f(x)}$. The superscript $-1$ denotes the inverse function, not a reciprocal: for $f(x)=2x$ the inverse is $x/2$, while the reciprocal is $1/(2x)$.
