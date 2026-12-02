# Legendre polynomials

Legendre polynomials solve Legendre's equation on the interval from minus one to one. They are orthogonal with respect to the constant weight.

## Evaluate a Legendre polynomial

Use the Rodrigues formula or the recurrence. The first polynomials are 1, x, (3x squared minus 1) over 2 and (5x cubed minus 3x) over 2. The value at plus or minus one is plus or minus one raised to n.

## Use orthogonality

The integral of P sub m P sub n over the interval is zero when m and n differ. When they agree the integral is 2 over 2n plus 1. This is the factor that normalises a Legendre expansion.

## Apply the recurrence

The three-term recurrence relates P sub n plus 1, P sub n and P sub n minus 1. It is the fastest way to evaluate a high-degree polynomial at a point. The recurrence is stable for arguments in the interval.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Legendre polynomials)

Legendre's equation $(1-x^2)y''-2xy'+n(n+1)y=0$ has, for integer $n\ge0$, the polynomial solution $P_n$ with $P_n(1)=1$, given by Rodrigues' formula $P_n(x)=\frac{1}{2^nn!}\frac{d^n}{dx^n}(x^2-1)^n$. The $P_n$ are orthogonal on $[-1,1]$ with weight 1, and $\|P_n\|^2=\frac{2}{2n+1}$.

## Proof

Differentiating $(x^2-1)^n$ $n+1$ times shows Rodrigues' expression solves the equation, since the $(n+1)$-st derivative of $(x^2-1)^n$ vanishes and the Leibniz expansion reproduces the equation. Orthogonality follows from Sturm-Liouville form $((1-x^2)y')'+n(n+1)y=0$: integrating the difference of the two equations against the other solution over $[-1,1]$ leaves a boundary term that vanishes because $1-x^2$ is zero at both ends.

## Worked example

Compute $P_2$ and check orthogonality against $P_1$.

**Step 1.** $P_2=\frac{1}{8}\frac{d^2}{dx^2}(x^4-2x^2+1)=\frac{1}{8}(12x^2-4)=\frac{3x^2-1}{2}$.

**Step 2.** $P_1=x$, so $\int_{-1}^{1}x\cdot\frac{3x^2-1}{2}dx=\frac12\Bigl[\frac{3x^4}{4}-\frac{x^2}{2}\Bigr]_{-1}^{1}=0$ by oddness.

**Step 3.** $\|P_2\|^2=\int_{-1}^1\frac{(3x^2-1)^2}{4}dx=\frac{1}{4}\cdot\frac{8}{5}=\frac25$.

**Answer.** $P_2=\frac{3x^2-1}{2}$, orthogonal to $P_1$ with norm squared $\frac25=\frac{2}{2\cdot2+1}$.

**Check.** $P_2(1)=\frac{3-1}{2}=1$, as required by the normalisation.

### Common mistake

Using the interval $[0,1]$ or weight $x$. Legendre polynomials are orthogonal on $[-1,1]$ with weight 1; the weight $x$ belongs to Bessel, and the half-interval changes every norm.
