# A definite integral by substitution

## Changing the limits

A definite integral by substitution changes the limits along with the variable: when the variable is replaced, the limits are expressed in the new variable too. So a limit of zero in x becomes the corresponding value of the substituted expression, and the two need not match.

Skipping that step and substituting back at the end is the longer route, and it is where most errors enter.

## Why the factor has to be there

Substitution is the chain rule read backwards, so the derivative of the inner function has to appear in the integrand. When it does, the substitution turns the integral into one of the standard form; when it does not, another method is needed.

That is why an integrand is inspected for a factor that is the derivative of something inside it rather than substituted blindly.

## Checking by differentiating

An antiderivative can always be checked by differentiating it, and that check costs one line. For a definite integral the check is on the antiderivative rather than the number, so it catches the substitution error rather than an arithmetic one.

The two checks are worth separating: a right antiderivative with a wrong evaluation is a different mistake from a wrong antiderivative.

## Theorem (integration by substitution)

Let $g$ be continuously differentiable on $[a,b]$ and let $f$ be continuous on
an interval containing $g([a,b])$. Then
$$ \int_a^b f(g(x))g'(x)\,dx=\int_{g(a)}^{g(b)}f(u)\,du . $$

## Proof

Let $F$ be an antiderivative of $f$, so $F'=f$. By the chain rule,
$$ \frac{d}{dx}F(g(x))=f(g(x))g'(x) . $$
The fundamental theorem applied to the left side gives
$$ \int_a^b f(g(x))g'(x)dx=F(g(b))-F(g(a)), $$
and the same theorem applied to $f$ on the interval between $g(a)$ and
$g(b)$ gives exactly the right-hand side.

## Worked example

Evaluate $\int_0^1 2xe^{x^2}dx$.

**Step 1.** Choose $u=x^2$, so $du=2x\,dx$, which is precisely the factor in
front of the exponential.

**Step 2.** Change the limits: $x=0$ gives $u=0$, and $x=1$ gives $u=1$.

**Step 3.** The integral becomes $\int_0^1e^u du=e^1-e^0=e-1$.

**Answer.** $\int_0^1 2xe^{x^2}dx=e-1\approx1.7183$.

**Check.** Differentiate $e^{x^2}$: the derivative is $2xe^{x^2}$, the
original integrand, so $e^{x^2}$ is the antiderivative and
$e-1$ is correct.

### Common mistake

Substituting back to $x$ but keeping the $u$-limits, or keeping the
$x$-limits after substituting. The two must agree: either evaluate in $u$ with
$u$-limits, or convert the antiderivative back to $x$ and use $x$-limits. A
second slip is dropping $du$ and integrating $e^{u}dx$, which is not the same
thing at all.
