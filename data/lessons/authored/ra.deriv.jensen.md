# Jensen's inequality

Jensen's inequality says a convex function of an average is at most the average of the values. It is the most used consequence of convexity.

## The finite form

For weights \(\lambda_i \ge 0\) summing to 1 and a convex \(f\), \(\sum \lambda_i f(x_i) \ge f\left(\sum \lambda_i x_i\right)\). Take \(f(t) = t^2\) with weights \(1/4\) on 1 and \(3/4\) on 3. The left side is 7 and the right side is 6.25.

## Weights and expectations

The weights are a probability distribution on finitely many points, so the inequality reads \(E[f(X)] \ge f(E[X])\). For \(f(t) = e^t\) with equal weights on 0 and \(\ln 4\), the mean of the values is 2.5 and \(e\) of the mean is 2. The exponential of an average is smaller than the average of exponentials.

## Equality cases

Equality holds when all the \(x_i\) with positive weight are equal, or when \(f\) is affine on the interval they span. For the strict case \(f(t) = t^2\) and points 1 and 3, equality would need \(7 = 6.25\), which fails. For the affine \(f(t) = 2t + 1\), the two sides agree at 6 on the same data.

Jensen's inequality converts an average inside a convex function into a bound outside it, and the equality case says when nothing is lost.

## Theorem (Jensen's inequality)

Let $\varphi$ be convex on an interval containing the values of $x_1, \ldots, x_n$, and let weights $\lambda_i \ge 0$ sum to $1$. Then $\varphi\left(\sum_i \lambda_i x_i\right) \le \sum_i \lambda_i \varphi(x_i)$.

## Proof

Induction on $n$, the case $n = 2$ being the definition of convexity. For the step, put $s = \sum_{i<n}\lambda_i > 0$ and $y = \sum_{i<n}\frac{\lambda_i}{s}x_i$. Then $\sum_i \lambda_i x_i = s y + \lambda_n x_n$ with weights $s$ and $\lambda_n$ summing to $1$, so convexity gives $\varphi(\cdot) \le s\varphi(y) + \lambda_n\varphi(x_n)$, and the induction hypothesis bounds $\varphi(y)$ by $\sum_{i<n}\frac{\lambda_i}{s}\varphi(x_i)$.

## Worked example

Apply Jensen to $\varphi(x) = x^2$ with $x_1 = 1$, $x_2 = 3$, weights $1/2$ each.

**Step 1.** The mean is $2$, with $\varphi(2) = 4$.

**Step 2.** The average of the values is $(1 + 9)/2 = 5$.

**Step 3.** Indeed $4 \le 5$.

**Answer.** The inequality holds with gap $1$, and the gap equals the variance $(1-2)^2/2 + (3-2)^2/2 = 1$.

**Check.** The identity $\mathbb{E}[X^2] - (\mathbb{E}X)^2 = \mathrm{Var}(X)$ shows the gap is exactly the variance, which is nonnegative.

### Counterexample

Convexity cannot be replaced by concavity. With $\varphi(x) = \log x$ and the same data, $\log 2 \approx 0.693$ while the average of $\log 1 = 0$ and $\log 3 \approx 1.0986$ is $0.5493$, so $\varphi(\text{mean}) >$ average of $\varphi$. For a concave function the inequality reverses, and applying Jensen in the convex direction gives a false bound.
