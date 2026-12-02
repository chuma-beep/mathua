# Newton's Method

**Newton's method:** follow the tangent line to the function at the current guess down to the axis, using $x_{k+1} = x_k - f(x_k)/f'(x_k)$.

## Following the tangent

Newton replaces the function near the current guess by its tangent line and takes the point where that line crosses the axis as the next guess. Where the function is close to linear the tangent is a good model, so the guess improves quickly. The step is the function value divided by the derivative, subtracted from the current point.

## Worked: one step for a square root

To solve the equation that the square of x equals c, the derivative is twice x, and the Newton step simplifies to the average of the current guess and c divided by it. For c equal to two and a starting guess of one, the next guess is one and a half, and then about one and four tenths. Each step roughly doubles the number of correct digits.

## Quadratic convergence and its price

Near a simple root Newton's method doubles the number of correct digits each step, a rate called quadratic convergence. It pays for this with the derivative, which must exist and be nonzero, and with a starting guess close enough to the root. Far from the root the tangent can point badly, and the method can overshoot or diverge.

## Theorem (Newton iteration and its quadratic convergence)

For $f\in C^2$ with a simple root $x^*$, the iteration $x_{k+1}=x_k-f(x_k)/f'(x_k)$ converges quadratically near $x^*$:
$$e_{k+1}=\frac{f''(\xi)}{2f'(x_k)}e_k^2 .$$

## Proof

Taylor expand $f$ about $x_k$ at the root: $0=f(x^*)=f(x_k)+f'(x_k)(x^*-x_k)+\tfrac12f''(\xi)(x^*-x_k)^2$. Dividing by $f'(x_k)$ and rearranging gives $x^*-x_{k+1}=\tfrac12f''(\xi)/f'(x_k)(x^*-x_k)^2$, which is the stated error relation; it is quadratic because the error appears squared.

## Worked example

Find $\sqrt2$ by Newton on $f(x)=x^2-2$ from $x_0=1$.
**Step 1.** $x_1=1-\frac{-1}{2}=1.5$.
**Step 2.** $x_2=1.5-\frac{0.25}{3}=1.41667$.
**Step 3.** $x_3=1.41667-\frac{0.00694}{2.83333}=1.41422$, correct to five decimals.

**Answer.** $\sqrt2$ to five decimals after three steps.

**Check.** The errors are $0.414$, $0.00245$, $1.5\times10^{-5}$, $5\times10^{-10}$: each is the square of the previous, as claimed.

### Common mistake

Starting where $f'=0$, such as $x_0=0$ for $x^2-2$, where the update is undefined, or near a multiple root where convergence degrades to linear.
