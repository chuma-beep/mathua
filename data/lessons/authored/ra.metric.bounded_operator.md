# Bounded linear operators

A bounded linear operator maps bounded sets to bounded sets. Its operator norm is the smallest constant that bounds the ratio of output to input.

## Operator norm

For a diagonal operator, the operator norm is the largest absolute diagonal entry. The operator stretches each coordinate independently. The maximum stretch is the norm.

## Boundedness test

Every finite matrix defines a bounded operator. The finite-dimensional unit ball is compact. A linear map on a finite-dimensional space is automatically bounded.

## Matrix example

Apply the operator to a vector by multiplying each component by its diagonal entry. The output components are the stretched inputs. The first component is the product of the first diagonal entry and the first input.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving on.

## Theorem (Continuity equals boundedness for linear maps)

A linear map $T : X \to Y$ between normed spaces is continuous if and only if there is $C \ge 0$ with $\|Tx\| \le C\|x\|$ for all $x$.

## Proof

If such a $C$ exists then $\|Tx - Ty\| \le C\|x - y\|$, so $T$ is Lipschitz and continuous. Conversely if $T$ is continuous at $0$, take $\delta > 0$ with $\|Tx\| \le 1$ whenever $\|x\| \le \delta$. For $x \ne 0$ put $u = \delta x/\|x\|$, so $\|u\| = \delta$ and $\|Tu\| \le 1$; linearity gives $\|Tx\| = \frac{\|x\|}{\delta}\|Tu\| \le \frac{1}{\delta}\|x\|$. Hence $C = 1/\delta$ works.

## Worked example

Bound the operator norm of $T(x_1, x_2) = (2x_1 + x_2, x_1 - x_2)$ on $\mathbb{R}^2$.

**Step 1.** $\|Tx\|^2 = (2x_1 + x_2)^2 + (x_1 - x_2)^2 = 5x_1^2 - 2x_1x_2 + 2x_2^2$.

**Step 2.** The matrix $\begin{pmatrix} 5 & -1 \\ -1 & 2\end{pmatrix}$ has eigenvalues $\frac{7 \pm \sqrt{13}}{2}$, the larger being $5.303$.

**Step 3.** So $\|Tx\| \le \sqrt{5.303}\,\|x\| \approx 2.303\|x\|$, and the bound is attained at an eigenvector.

**Answer.** $\|T\| = \sqrt{(7 + \sqrt{13})/2} \approx 2.303$.

**Check.** At $x = (1, -0.434)$ we get $Tx = (1.566, 1.434)$ with norm $2.123$ and $\|x\| = 1.090$, whose ratio $1.948$ is below the bound, consistent with the eigenvector being the maximiser.

### Counterexample

Linear maps between normed spaces need not be bounded, which is why the theorem is about a hypothesis rather than a tautology. On the space of polynomials with the supremum norm on $[0,1]$, differentiation is linear and unbounded: the polynomial $p_n(t) = t^n$ has $\|p_n\| = 1$ while $\|p_n'\| = n$. No constant $C$ dominates $n$ for all $n$, so differentiation is discontinuous, and the space is incomplete.
