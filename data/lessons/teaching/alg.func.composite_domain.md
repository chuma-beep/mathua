# Domain of a Composite Function

## Composition Order

The composite function f(g(x)) applies g first and then f. Its domain is not simply the domain of g. A value x must be allowed by g, and the output g(x) must be allowed by f. Both conditions have to hold, so the domain of the composite is the set of x in the domain of g for which g(x) lies in the domain of f. Missing the second condition is the usual mistake.

## Inner Domain

A systematic method is to find the inner domain first, then solve the inequality or equation that keeps the inner output inside the outer domain. If g(x) = x - 4 and f(u) = sqrt(u), then g is defined everywhere but the composite requires x - 4 >= 0, so the domain is x >= 4. If the inner function already has a restriction, such as a denominator, intersect that restriction with the new one rather than replacing it.

## Outer Restrictions

Composition is not commutative in general, and the two orders can have different domains. The notation (f o g)(x) means f(g(x)), not g(f(x)). When simplifying a composite expression, keep the domain restriction even if the simplified formula appears to be defined more widely, because the simplification can cancel a restriction that was present in the original composition.

## Theorem (the domain of a composition)

The domain of $f\\circ g$ is $\\{x\\in D_g: g(x)\\in D_f\\}$, a subset of $D_g$ determined by where the inner output is admissible.

## Worked example

**Step 1.** $D_g=\mathbb R$ since $g(x)=x-2$ is a polynomial.
**Step 2.** Need $g(x)\in D_f$, that is $x-2\ge0$.
**Step 3.** So $x\ge2$.

**Answer.** Domain $[2,\infty)$, where $(f\circ g)(x)=\sqrt{x-2}$.

**Check.** At $x=6$: $\sqrt4=2$; at $x=1$ the inner value $-1$ is outside $D_f$.

### Common mistake

Writing $\mathbb R$ because both formulas look defined, ignoring the restricted range of $g$.
