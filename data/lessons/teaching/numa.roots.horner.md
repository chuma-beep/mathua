# Horner's Method and Polynomial Roots

**Horner's method:** evaluate a polynomial by nested multiplication, from the highest coefficient down, using one multiplication and one addition per term.

## Nested multiplication

Writing the polynomial in the nested form factors out the powers of x, so each step multiplies the running total by x and adds the next coefficient. Starting from the leading coefficient and working down evaluates the polynomial with the fewest possible operations. The same scheme, read as synthetic division, also gives the value of the derivative.

## Worked: a small evaluation

The polynomial with coefficients one, two and three, read from the constant term up, is one plus two x plus three x squared. Evaluated at two by nesting, the scheme forms three, then three times two plus two is eight, then eight times two plus one is seventeen. Direct substitution gives the same seventeen with more multiplications.

## From evaluation to roots

Horner's scheme is the engine of synthetic division, which deflates a polynomial once a root is known. Newton's method for polynomials uses Horner to get both the value and the derivative cheaply at each step. This is why polynomial root finding is fast in practice: each Newton step costs only a pair of nested passes.

## Theorem (Horner's rule evaluates and divides in $n$ multiplications)

Writing $p(x)=a_0+x(a_1+x(a_2+\cdots+xa_n))$ evaluates $p$ with $n$ multiplications and $n$ additions, and the same recurrence with $b_n=a_n$, $b_{k}=a_k+xb_{k+1}$ produces the quotient of $p$ by $x-x_0$ when $x=x_0$, with remainder $b_0$.

## Proof

The nested form is an exact rearrangement by distributivity, so each multiplication by $x$ and addition reproduces one level of the polynomial; counting gives $n$ of each. For the division claim, $p(x)-b_0=(x-x_0)(b_1+b_2x+\cdots+b_nx^{n-1})$ is verified by expanding the right side and matching coefficients with the recurrence.

## Worked example

Evaluate $p(x)=2x^3-3x^2+4x-5$ at $x=2$ and divide.
**Step 1.** Coefficients $2,-3,4,-5$; start $b_3=2$.
**Step 2.** $b_2=-3+2(2)=1$; $b_1=4+2(1)=6$; $b_0=-5+2(6)=7$.
**Step 3.** The quotient is $2x^2+x+6$ with remainder 7.

**Answer.** $p(2)=7$, quotient $2x^2+x+6$.

**Check.** $(x-2)(2x^2+x+6)+7=2x^3-3x^2+4x-5$, matching the division identity.

### Common mistake

Starting the recurrence from the constant term, which evaluates the polynomial at the wrong end and reverses the quotient.
