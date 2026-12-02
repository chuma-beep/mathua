# Composition of functions

## Inside out

The composition \((f \circ g)(x)\) means \(f(g(x))\): apply \(g\) first and then \(f\). The order of the letters is the reverse of the order of the operations, which is the single most common mistake in reading a composition.

For \(f(x) = 2x + 1\) and \(g(x) = 3x - 4\), the composition at \(x = 2\) is \(g(2) = 2\) and then \(f(2) = 5\), so \((f \circ g)(2) = 5\).

## Order matters

Composition is not commutative in general: \((f \circ g)\) and \((g \circ f)\) are different functions, and either may exist while the other does not, since the range of the inner function has to lie inside the domain of the outer one.

That condition on the domain is what makes composition harder than multiplication: two functions can be multiplied always, but not always composed.

## Composition and inverses

Composing a function with its inverse gives the identity, in either order: \(f(f^{-1}(x)) = x\) and \(f^{-1}(f(x)) = x\). That is the definition of an inverse stated as a composition, and it is how an inverse is checked.

A composition of two one-to-one functions is one-to-one, and its inverse is the composition of the inverses in the opposite order, which is the rule for undoing a chain of operations written in the language of functions.

## Theorem (composition and its domain)

$(f\circ g)(x)=f\bigl(g(x)\bigr)$, and its domain is $\{x\in D_g : g(x)\in D_f\}$. Composition is not commutative: in general $f\circ g\neq g\circ f$.

## Proof

To compute $f(g(x))$ one must first compute $g(x)$, which requires $x\in D_g$, and then apply $f$ to that output, which requires the output to lie in $D_f$. Both conditions together are exactly the stated set. Non-commutativity is shown by an example in the worked part.

## Worked example

Let $f(x)=\sqrt{x-1}$ and $g(x)=x^{2}$.

**Step 1.** Inner function first: $g(2)=4$.

**Step 2.** Apply the outer function: $f(4)=\sqrt{3}$.

**Step 3.** Compute the domain: $g(x)=x^{2}$ is defined everywhere, and $f$ requires its input to be at least $1$, so $x^{2}\ge 1$, that is $|x|\ge 1$.

**Step 4.** Compare the other order: $(g\circ f)(x)=\bigl(\sqrt{x-1}\bigr)^{2}=x-1$ on $[1,\infty)$, which is a different function with a different domain and a different formula.

**Answer.** $(f\circ g)(2)=\sqrt{3}\approx 1.732$ with domain $(-\infty,-1]\cup[1,\infty)$.

**Check.** $g(2)=4\ge 1$, so the composite is legal at $2$; at $x=0$ the value $g(0)=0<1$ is outside the outer domain, so the composite is undefined there, matching the computed domain.

### Common mistake

Reading $f\circ g$ as $f(x)\cdot g(x)$, or composing in the order written left to right. The rightmost function acts first, and the domain of the composite is not simply the domain of either piece.
