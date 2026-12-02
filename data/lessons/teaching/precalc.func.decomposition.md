# Decomposing a Function

**Decomposition:** Writing a function $h$ as a composition $h(x) = f(g(x))$, choosing an outer function $f$ and an inner function $g$. It is composition in reverse, and the decomposition is not unique.

## Composition in reverse

To decompose, look for the outermost operation: the last thing done to the input. That operation becomes $f$, and everything inside it becomes $g$. For $h(x) = (x+1)^2$, squaring is outermost, so $f(u) = u^2$ and $g(x) = x+1$.

## Worked: (x + 1)^2

1. Identify the outer operation: squaring.
2. Set $f(u) = u^2$ and $g(x) = x + 1$.
3. Check: $f(g(x)) = (x+1)^2 = h(x)$.

## More than one valid decomposition

The same $h$ can be decomposed in several ways. $(x+1)^2$ is also $f(g(x))$ with $f(u) = u$ and $g(x) = (x+1)^2$, or with $f(u) = (u+1)^2$ and $g(x) = x$. The useful decomposition names a genuinely simpler outer function, which is why the derivative and integral rules are stated in terms of an inner function.

A good check is to compose the proposed pair and compare domains, not only formulas. Cancelling or simplifying inside $g$ can lose a value that the original $h$ excluded, so the decomposition is valid only where both the inner expression and the outer function are defined.

## Theorem (every composite has a decomposition, and it is not unique)

If $h(x)=f(g(x))$ for all $x$ in the domain of $h$, then $(f,g)$ is a decomposition of $h$. A decomposition is never unique: the identity $h(x)=(h\circ \mathrm{id})(x)$ and the chain $h=(h\circ u^{-1})\circ u$ both work whenever the pieces are defined.

## Proof

Substitution gives $h(x)=f(g(x))$ by hypothesis. For non-uniqueness, take $u(x)=x$ and $f=h$: then $f(g(x))=h(x)$ with $g=\mathrm{id}$. Taking $u(x)=x+1$ gives the inner function $g(x)=x+1$ and outer $f(t)=h(t-1)$, which also composes to $h$.

## Worked example

**Step 1.** Let $h(x)=\sqrt{x^2+1}$.

**Step 2.** Choose the inner function as what is inside the root: $g(x)=x^2+1$.

**Step 3.** Choose the outer function as the root: $f(u)=\sqrt{u}$.

**Step 4.** Compose and confirm: $f(g(x))=\sqrt{x^2+1}=h(x)$.

**Answer.** One decomposition is $g(x)=x^2+1$ with $f(u)=\sqrt u$; for instance $g(x)=x^2$, $f(u)=\sqrt{u+1}$ is another.

**Check.** Both composites agree with $h$ at $x=2$: $\sqrt5\approx 2.2361$.

### Common mistake

Reversing the order, writing $f(x)=\sqrt x$ and $g(x)=x^2+1$ but then evaluating $g(f(x))=x+1$. Composition is not commutative, so the inner function must be the one applied first.
