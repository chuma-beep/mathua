# Conditioning of errors

The condition number amplifies data perturbations into solution perturbations. It is the factor that separates a stable algorithm from an accurate answer.

## Amplification

A relative data perturbation of size delta can produce a relative solution perturbation of size kappa times delta. The condition number is the worst-case ratio.

## Digits

If the condition number has d decimal digits, roughly d digits of the answer can be lost. This is the practical reading of the bound.

## Geometry

The condition number measures how close the matrix is to singular. A large value means some directions are nearly collapsed.

To check your understanding, perturb the data, count digits of kappa and measure near-singularity.

Conditioning is a property of the problem, and no algorithm can remove it.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (error amplification is the condition number)

For the relative error $\|\delta x\|/\|x\|$ caused by a relative perturbation $\|\delta b\|/\|b\|$, the worst case over all $b$ and $\delta b$ is attained with amplification exactly $\kappa(A)=\|A\|\|A^{-1}\|$.

## Proof

From $\delta x=A^{-1}\delta b$ we get $\|\delta x\|\le\|A^{-1}\|\|\delta b\|$ and $\|b\|\le\|A\|\|x\|$, hence the ratio is at most $\kappa$. For sharpness take $x$ nearly a right singular vector of $A$ with the smallest singular value, so that $\|Ax\|=\sigma_{\min}\|x\|$, and perturb $b$ along $Ax$; then the ratio approaches $\kappa$.

## Worked example

$A=\begin{pmatrix}1&0\\0&10^{-3}\end{pmatrix}$, $b=(1,10^{-3})$, $\delta b=(0,\varepsilon)$.

**Step 1.** $\|\delta b\|/\|b\|=\varepsilon/\sqrt{2}\approx0.707\varepsilon$.

**Step 2.** $\delta x=(0,10^{3}\varepsilon)$, so $\|\delta x\|/\|x\|=10^{3}\varepsilon/\sqrt2$.

**Answer.** Amplification is $10^{3}=\kappa$, independent of the size of $\varepsilon$.

**Check.** The singular values are $1$ and $10^{-3}$, so $\kappa=10^{3}$, as used.

### Common mistake

Thinking a well-conditioned problem needs no stable algorithm, or that a stable algorithm makes an ill-conditioned problem accurate.
