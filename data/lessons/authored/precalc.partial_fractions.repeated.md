# Partial fractions with repeated factors

A repeated linear factor needs one term for each power of the factor. The coefficients are found by clearing denominators.

## Repeated linear factors

For a denominator with a squared linear factor, the decomposition includes a term over the factor and a term over its square. The numerator of the squared term is a constant. The other term may also be constant when the factor is linear.

## Clearing denominators

Multiply both sides by the full denominator. The result is a polynomial identity. Evaluate at the repeated root to isolate the highest-power coefficient.

## Evaluating coefficients

Compare coefficients or substitute convenient values to find the remaining constants. A coefficient can also be read from the numerator at a chosen point. Check the decomposition by combining the terms again.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.
The same three moves apply to every generated instance of this concept. Keep the arithmetic exact and check the sign or range before submitting.

## Theorem (repeated linear factors)

If $D(x)$ contains $(x-r)^m$ then the decomposition needs one term per power:
$$ \frac{N(x)}{D(x)}=\frac{A_1}{x-r}+\frac{A_2}{(x-r)^2}+\cdots+\frac{A_m}{(x-r)^m}+(\text{other terms}). $$
The coefficients are unique, and the last one is found by covering up $(x-r)^m$ and evaluating at $r$.

## Proof

Multiply by $D(x)$. The term $A_k/(x-r)^k$ contributes $A_k(x-r)^{m-k}\prod_{\text{other}}(x-r_j)$, so the right side is a polynomial of degree $m-1$ in $x$ in the local factor. Equating coefficients of $(x-r)^0,\dots,(x-r)^{m-1}$ gives $m$ independent linear equations in $A_1,\dots,A_m$ (the system is triangular: the coefficient of $(x-r)^0$ is $A_m$ times a nonzero constant), hence a unique solution.

## Worked example

Decompose $\dfrac{x^2+1}{x(x-1)^2}$.

**Step 1.** Set $\dfrac{x^2+1}{x(x-1)^2}=\dfrac{A}{x}+\dfrac{B}{x-1}+\dfrac{C}{(x-1)^2}$.

**Step 2.** Multiply out: $x^2+1=A(x-1)^2+Bx(x-1)+Cx$.

**Step 3.** $x=0$: $1=A(1)$, so $A=1$. $x=1$: $2=C$, so $C=2$.

**Step 4.** Compare $x^2$ coefficients: $1=A+B=1+B$, so $B=0$.

**Step 5.** Check at $x=2$: left $\dfrac{5}{2}$; right $\dfrac12+\dfrac{2}{1}=\dfrac52$.

**Answer.** $\dfrac{x^2+1}{x(x-1)^2}=\dfrac{1}{x}+\dfrac{2}{(x-1)^2}$.

**Check.** At $x=3$: left $\dfrac{10}{12}=\dfrac56$; right $\dfrac13+\dfrac{2}{4}=\dfrac13+\dfrac12=\dfrac56$.

### Common mistake

Writing a single $\dfrac{B}{x-1}$ term and dropping $\dfrac{C}{(x-1)^2}$. With a repeated factor the lower powers must all appear, and $B$ can legitimately be zero (as here).
