# Generating Functions

**Ordinary generating function:** For a sequence $(a_n)$, $A(x)=\sum_{n\ge0}a_nx^n$. Convolution $c_n=\sum_k a_kb_{n-k}$ is exactly coefficient extraction from the product $C(x)=A(x)B(x)$. The **exponential** generating function $E(x)=\sum a_nx^n/n!$ plays the same role for labelled structures, where products give binomial convolution.

## Worked: $1/(1-x)$ holds all ones

Multiply out $(1-x)(1+x+x^2+\cdots)$:
1. $x^k-x^{k+1}$ telescopes: every power cancels except the leading 1.
2. So $(1-x)\sum_{n\ge0}x^n=1$, i.e. $\sum_{n\ge0}x^n=1/(1-x)$.
3. Every coefficient is 1, matching the constant sequence $a_n=1$.

So $1/(1-x)$ is the ordinary generating function of $(1,1,1,\dots)$, and shifting gives $x^k/(1-x)$ for the sequence starting with $k$ zeros.

## Worked: Fibonacci closed form

Let $A(x)=\sum_{n\ge0}a_nx^n$ with $a_0=0$, $a_1=1$, $a_n=a_{n-1}+a_{n-2}$:
1. $A-xA-x^2A$ kills every recurrence relation, leaving only the $a_1$ term: $A(x)-xA(x)-x^2A(x)=x$.
2. Solve: $A(x)=x/(1-x-x^2)$.
3. Expand: $x+x^2+2x^3+3x^4+5x^5+\cdots$, and the coefficients $0,1,1,2,3,5,\dots$ are the Fibonacci numbers.

So a linear recurrence becomes one algebraic equation for $A(x)$, and series expansion reads the sequence back off.

## Ordinary versus exponential

For unlabelled classes use ordinary products; for labelled ones divide by factorials first. The product $E(x)=e^x\cdot e^x$ has coefficients $\sum_k\binom{n}{k}=2^n$: choosing which $k$ of $n$ labels go left is binomial convolution. In general, ordinary generating functions multiply by convolution, exponential ones by binomial convolution.

## Theorem (ordinary generating functions turn convolution into products)

Let $G(x) = \sum_{n\ge0} a_nx^n$ and $H(x) = \sum_{n\ge0} b_nx^n$. Then the coefficient of $x^n$ in $G(x)H(x)$ is $\sum_{k=0}^n a_kb_{n-k}$.

## Proof

Multiply the two series and collect powers of $x$. The coefficient of $x^n$ receives exactly the products $a_kx^k\cdot b_{n-k}x^{n-k}$ with $k = 0, \dots, n$, because those are the only pairs whose exponents sum to $n$. Absolute convergence is not needed: generating functions are formal power series, so the collected sum is a definition rather than an analytic identity.

## Worked example

Find the generating function of the Fibonacci numbers $a_0 = 0$, $a_1 = 1$, $a_n = a_{n-1} + a_{n-2}$.

**Step 1.** Let $G(x) = \sum_{n\ge0} a_nx^n$.

**Step 2.** The recurrence gives $G(x) - a_0 - a_1x = x(G(x) - a_0) + x^2G(x)$.

**Step 3.** With $a_0 = 0$, $a_1 = 1$: $G(x) - x = xG(x) + x^2G(x)$.

**Step 4.** Solve: $G(x)(1 - x - x^2) = x$, so $G(x) = \frac{x}{1 - x - x^2}$.

**Answer.** $G(x) = \frac{x}{1 - x - x^2} = x + x^2 + 2x^3 + 3x^4 + 5x^5 + \cdots$.

**Check.** Expanding $\frac{x}{1-x-x^2}$ by the geometric series in $x + x^2$ reproduces the coefficients $0, 1, 1, 2, 3, 5$, matching the Fibonacci sequence.

### Common mistake

Shifting the index when multiplying by $x$. The term $xG(x)$ has coefficients $a_{n-1}$, so starting the sum at $n = 0$ silently uses $a_{-1}$; the corresponding initial terms must be removed from the left side.
