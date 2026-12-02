# Jensen's formula

Jensen's formula relates the mean of the logarithm of the modulus on a circle to the zeros inside.

## Evaluate the integral

The integral of log modulus of f on the circle is the log of f at the centre plus the zero count. The mean-value property of harmonic functions gives the centre value. The zeros add one log term each.

## Count zeros inside

Each zero inside the circle contributes log of r over the modulus of the zero. The count is weighted by the zero positions. A zero on the boundary needs a limiting argument.

## Apply Jensen's formula

The formula converts a boundary integral into a zero count. It is a tool for entire and meromorphic functions. It also gives a growth estimate for the number of zeros.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Jensen's formula)

Let $f$ be analytic on a disc containing $|z|\le R$, with $f(0)\ne0$ and zeros $a_1,\dots,a_N$ inside the disc counted with multiplicity. Then
$$ \log|f(0)|=\sum_{k=1}^{N}\log\frac{|a_k|}{R}+\frac{1}{2\pi}\int_0^{2\pi}\log|f(Re^{i\theta})|\,d\theta. $$

## Proof

Write $f(z)=B(z)g(z)$ where $B(z)=\prod_k\frac{R(z-a_k)}{R^2-\overline{a_k}z}$ is the finite Blaschke product and $g$ is analytic and zero-free on $|z|\le R$. Each factor of $B$ has modulus $1$ on $|z|=R$, so $\log|f|=\log|g|$ there, while at $0$ we have $|B(0)|=\prod|a_k|/R$. Since $g$ is zero-free, $\log|g|$ is harmonic, and the mean value property gives $\log|g(0)|=\frac{1}{2\pi}\int\log|g(Re^{i\theta})|d\theta$. Adding $\log|B(0)|$ gives the formula.

## Worked example

Apply the formula to $f(z)=z-\tfrac12$ on $|z|\le1$.

**Step 1.** One zero $a_1=\tfrac12$ inside, so $\log|B(0)|=\log\frac12\approx-0.6931$.

**Step 2.** $|f(0)|=\tfrac12$, so $\log|f(0)|=-\log2\approx-0.6931$.

**Step 3.** The formula predicts $\frac{1}{2\pi}\int_0^{2\pi}\log|e^{i\theta}-\tfrac12|\,d\theta=0$.

**Answer.** The mean of $\log|e^{i\theta}-\tfrac12|$ over the unit circle is $0$, and $\log|f(0)|=-\log2$.

**Check.** Directly, $|e^{i\theta}-\frac12|^2=\frac54-\cos\theta$, and the identity $\frac{1}{2\pi}\int_0^{2\pi}\log(a-b\cos\theta)d\theta=\log\frac{a+\sqrt{a^2-b^2}}{2}$ with $a=\frac54$, $b=1$ gives $\log\frac{5/4+3/4}{2}=\log1=0$, confirming the formula.

### Common mistake

Zeros on the circle or a zero at the centre break the naive statement. If $f(0)=0$ the left side is $-\infty$ and the formula must be read in the extended sense; applying it as a finite equality, for instance to $f(z)=z$ where $a_1=0$ and the left side diverges, produces a meaningless subtraction of infinities.
