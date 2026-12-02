# Solving logarithmic equations

## Undoing the logarithm

An equation \(\log_a x = k\) is solved by undoing the logarithm with its inverse, the exponential: \(x = a^k\). For \(\log_2 x = 5\) the solution is \(x = 32\).

The domain must be checked, since a logarithm is only defined for positive arguments, and the exponential step produces a positive number automatically.

## Checking for extraneous solutions

An equation that combines two logarithms into one, such as \(\log_a(\text{first}) = \log_a(\text{second})\), is solved by equating the arguments. That step can produce a value for which one of the original arguments is negative or zero, and such a value must be discarded rather than kept.

This is the one place where solving a logarithmic equation differs from solving an exponential one: the algebraic step is safe, but the domain is not preserved by it.

## Equations with a sum of logarithms

A sum of logarithms becomes the logarithm of a product, and a difference becomes a quotient. Rewriting first is what makes the equation one logarithm on each side, after which the arguments can be equated and the domain checked.

For \(\log_2 x + \log_2(x - 2) = 3\), the product form gives \(x(x-2) = 8\), whose solutions are 4 and -2, and the negative one is discarded because the original logarithm required \(x > 2\).

## Theorem (solving logarithmic equations requires the domain first)

An equation containing $\log_b u(x)$ is equivalent to its log-free form only on the set where every argument is positive. Solutions of the transformed equation outside that set are extraneous and must be discarded.

## Proof

$\log_b$ is defined only for positive arguments, and on that domain it is injective with $\log_b u=\log_b v\iff u=v$. Applying the equivalence on the restricted domain is valid; extending it outside is not, since the original expression has no value there.

## Worked example

Solve $\log_2 x+\log_2(x-2)=3$.

**Step 1.** Domain: $x>0$ and $x-2>0$, so $x>2$.

**Step 2.** Combine: $\log_2\bigl(x(x-2)\bigr)=3$, so $x(x-2)=8$.

**Step 3.** $x^{2}-2x-8=0$ gives $(x-4)(x+2)=0$, so $x=4$ or $x=-2$.

**Step 4.** $-2$ violates $x>2$; it is extraneous.

**Answer.** $x=4$.

**Check.** $\log_2 4+\log_2 2=2+1=3$.

### Common mistake

Reporting both roots. Substituting $x=-2$ asks for $\log_2(-2)$, which does not exist.

## Theorem (exponential equations reduce to a polynomial by substitution)

An equation of the form $a^{2u}+pa^{u}+q=0$ becomes a quadratic in $y=a^{u}$, and only positive roots of that quadratic are admissible.
