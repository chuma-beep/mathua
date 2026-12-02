# Integration by Parts

**Integration by parts:** the product rule read backwards turns an integral of a product into a boundary term minus another integral, trading a product for something easier.

## The rule and its origin

Integrating both sides of the product rule gives the integration by parts formula: the integral of u times the derivative of v equals the product of u and v minus the integral of v times the derivative of u, all understood on a definite interval with the product evaluated at the endpoints. The point is to move the derivative from one factor to the other. Choosing which factor to differentiate is the whole art, and the usual guide is to differentiate the factor that simplifies, such as a polynomial, and integrate the factor that stays simple.

## Worked: a polynomial times an exponential

For the integrand that multiplies the input by the exponential, differentiating the input turns it into a constant and integrating the exponential leaves it essentially unchanged. Applying the formula gives a boundary term of the product evaluated at the endpoints minus the integral of the exponential alone. The remaining integral is elementary, so the whole computation reduces to one boundary evaluation and one easy antiderivative, which is why this integrand is the standard first example of the technique.

## Repeated and tabular use

When the factor being differentiated is a polynomial of higher degree, the rule is applied repeatedly until the derivative becomes zero, and the boundary terms accumulate. Organising the repetitions in a table, differentiating down one column and integrating across the other, keeps track of the alternating signs and the decreasing degree. The same formula is the source of the reduction formulas for powers of trigonometric and logarithmic functions, where each application lowers an exponent by one instead of killing a factor outright.

## Theorem (Integration by parts)

Let $f, g$ be continuously differentiable on $[a,b]$. Then $\int_a^b f g' = f(b)g(b) - f(a)g(a) - \int_a^b f' g$.

## Proof

The product rule gives $(fg)' = f'g + fg'$. Integrating both sides over $[a,b]$ and applying the fundamental theorem of calculus to the left side yields $f(b)g(b) - f(a)g(a) = \int f'g + \int fg'$, which rearranges to the stated identity.

## Worked example

Compute $\int_0^1 x e^x\,dx$.

**Step 1.** Take $f = x$ and $g' = e^x$, so $f' = 1$ and $g = e^x$.

**Step 2.** Then $\int_0^1 xe^x dx = [xe^x]_0^1 - \int_0^1 e^x dx = e - (e - 1)$.

**Step 3.** Simplify: $e - e + 1 = 1$.

**Answer.** $\int_0^1 x e^x dx = 1$.

**Check.** Differentiating $x e^x - e^x = (x-1)e^x$ gives $xe^x$, so the antiderivative is correct, and its values at $0$ and $1$ differ by $0 - (-1) = 1$.

### Counterexample

The hypothesis of continuous differentiability is not decorative, and a naive application to a non-smooth factor fails. Take $f(x) = |x|$ and $g' = 1$ on $[-1,1]$. The formula would give $[|x|x]_{-1}^{1} - \int_{-1}^{1}\mathrm{sgn}(x)\cdot x\,dx = 2 - 2\cdot\frac12 = 1$, but directly $\int_{-1}^{1}|x|dx = 1$, so this case happens to agree; replace $f$ by the step function, which is not differentiable, and the boundary term is no longer defined, showing the integration by parts identity needs a genuine derivative.
