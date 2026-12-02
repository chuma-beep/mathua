# The Factor Theorem

**Factor theorem:** a polynomial has the linear factor x minus r exactly when its value at r is zero, so roots and factors are two views of the same fact.

## Roots and factors

Dividing a polynomial by a linear factor leaves a remainder equal to the polynomial evaluated at the corresponding number, a fact known as the remainder theorem. When that remainder is zero the division is exact and the linear expression is a factor. The factor theorem is this statement specialised to a zero remainder, and it lets a root be tested either by substitution or by division.

## Finding factors

To test whether a given linear expression divides a polynomial, evaluate the polynomial at the corresponding number: a zero value confirms the factor, and any other value is the remainder. Once one factor is found, dividing it out lowers the degree and the search continues on a smaller polynomial. Repeatedly removing factors eventually leaves an expression that can be factored by the ordinary methods.

## Consequences for graphs

Because a factor corresponds to a zero value, the roots of a polynomial are exactly the places its graph crosses or touches the horizontal axis. A root from a repeated factor makes the graph touch the axis and turn back rather than cross it, which is why multiplicity shows up in the picture. Counting the roots with multiplicity gives the degree, which is the fundamental theorem of algebra read as a statement about factors.

## Theorem (the factor theorem)

$(x-r)$ is a factor of $p$ if and only if $p(r)=0$; more generally the remainder on dividing $p$ by $x-r$ is $p(r)$.

## Proof

Division gives $p(x)=(x-r)q(x)+R$ with $R$ constant, since the divisor has degree one. Substituting $x=r$ kills the first term, so $p(r)=R$; hence $R=0$ exactly when $p(r)=0$.

## Worked example

**Step 1.** $p(x)=x^3-2x^2-5x+6$ and $r=1$.
**Step 2.** $p(1)=1-2-5+6=0$.
**Step 3.** Divide: $p=(x-1)(x^2-x-6)=(x-1)(x-3)(x+2)$.

**Answer.** $(x-1)$ is a factor and the full factorisation is $(x-1)(x-3)(x+2)$.

**Check.** Expanding gives $x^3-2x^2-5x+6$ as required.

### Common mistake

using the factor theorem in one direction only, or substituting the wrong sign for $x+2$.
