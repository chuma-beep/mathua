# Backward error

Backward error asks which nearby problem the computed answer solves exactly. A small backward error means the algorithm is stable, whatever the forward error.

## Definition

The backward error is the smallest perturbation of the data for which the computed answer is exact. It is measured relative to the data scale.

## Stability

An algorithm is backward stable when its backward error is of the order of machine epsilon. Gaussian elimination with partial pivoting has this property in practice.

## Transfer

Forward error is bounded by the condition number times backward error. A stable algorithm on an ill-conditioned problem can still return a poor answer.

To check your understanding, perturb the data, compare with epsilon and multiply by the condition.

Backward error attributes rounding to the problem, and condition attributes the rest to the problem's sensitivity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (backward error interpretation)

If the computed $\hat x$ is the exact solution of $(A+\delta A)\hat x=b$ with $\|\delta A\|\le\eta\|A\|$, then $\eta$ is the normwise backward error, and it is computable as $\eta=\|r\|/(\|A\|\|\hat x\|)$ for the smallest such $\delta A$ in the norm.

## Proof

The residual satisfies $r=b-A\hat x=\delta A\,\hat x$, so $\|r\|\le\|\delta A\|\|\hat x\|$ and any $\delta A$ reproducing $\hat x$ has norm at least $\|r\|/\|\hat x\|$. Conversely $\delta A=r\hat x^{\mathsf T}/(\hat x^{\mathsf T}\hat x)$ attains that norm, since it maps $\hat x$ to $r$.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, $b=(1,10^{-3})$, $\hat x=(1,0)$.

**Step 1.** $r=b-A\hat x=(0,10^{-3})$, $\|r\|=10^{-3}$.

**Step 2.** $\|A\|=1$, $\|\hat x\|=1$, so the backward error is $10^{-3}$.

**Answer.** $\hat x$ is the exact solution of a problem only $10^{-3}$ relatively different from the given one.

**Check.** $\delta A=\begin{pmatrix}0&0\\10^{-3}&0\end{pmatrix}$ has norm $10^{-3}$ and indeed $(A+\delta A)\hat x=(1,10^{-3})$.

### Common mistake

Confusing backward with forward error. A method can be backward stable (small $\delta A$) and still return a poor answer when the problem is ill-conditioned.
