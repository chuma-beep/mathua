# Simplifying Complex Fractions

**Complex fraction:** a fraction whose numerator or denominator is itself a fraction; it is simplified by rewriting the division as a multiplication by the reciprocal.

## Dividing is multiplying by the reciprocal

A fraction divided by a fraction is the product of the first and the reciprocal of the second, so a complex fraction collapses to a single fraction in one step. The numerator goes on top of the result and the denominator's numerator and denominator swap below. Clearing the inner fractions this way is faster and less error-prone than multiplying every part by a common denominator.

## Combining the inner parts first

When the numerator or denominator is a sum of fractions rather than a single fraction, it must first be written over a common denominator. Only after each part is a single fraction does the reciprocal rule apply. Doing the work in this order avoids the common mistake of inverting a sum term by term, which is not valid.

## Keeping track of restrictions

Every simplification of a complex fraction carries hidden restrictions, because each denominator that appears forbids a value of the variable. These restrictions must be recorded even after the factor that caused them cancels, since the original expression was undefined there. The final simplified form is equal to the original on the common domain, and the domain is the intersection of all the denominators' admissible values.

## Theorem (clearing a complex fraction)

A fraction whose numerator and denominator are themselves fractions is simplified by multiplying both by the least common denominator of all the inner fractions.

## Proof

Multiplication of numerator and denominator by the same nonzero quantity $L$ does not change the value. Choosing $L$ to be the least common denominator of every inner fraction makes each inner quotient an integer combination of polynomials, so the result is a single rational expression.

## Worked example

Simplify $\dfrac{\frac1x+\frac1y}{\frac1x-\frac1y}$.

**Step 1.** The inner denominators have lcm $xy$.

**Step 2.** Multiply top and bottom by $xy$: numerator $y+x$, denominator $y-x$.

**Step 3.** So the value is $\dfrac{x+y}{y-x}$ for $x,y\neq0$ and $x\neq y$.

**Answer.** $\dfrac{x+y}{y-x}$.

**Check.** At $x=2$, $y=6$: top $\frac12+\frac16=0.6667$, bottom $\frac12-\frac16=0.3333$, ratio $2$; and $\frac{8}{4}=2$.

### Common mistake

Multiplying only the top by $xy$, which changes the value instead of preserving it.
