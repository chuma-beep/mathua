# Maximum mean discrepancy

Maximum mean discrepancy measures the distance between two distributions by comparing their mean embeddings in a reproducing kernel Hilbert space. It is zero exactly when the embeddings agree.

## The embedding

A distribution maps to the mean of the kernel sections over its support. Two distributions with the same embedding are indistinguishable to the kernel.

## The estimator

The biased estimator averages kernel values within and across the two samples. With \(m\) and \(n\) points it uses \(m^2+n^2+2mn\) kernel evaluations.

## The test

A permutation test calibrates the statistic under the null. The kernel choice sets which differences the test can detect.

To check your understanding, define the mean map, average within each sample and permute the labels.

MMD turns a two-sample question into a distance between mean embeddings.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (maximum mean discrepancy is a distance between distributions)

With mean embeddings $\mu_P=E_P[\phi(X)]$, $\mathrm{MMD}^2(P,Q)=\|\mu_P-\mu_Q\|^2=E[k(X,X')]+E[k(Y,Y')]-2E[k(X,Y)]$, and it is zero exactly when $P=Q$ for a characteristic kernel such as the RBF.

## Proof

Expanding the squared norm of the difference of means gives the three expectation terms, since $\|\mu_P\|^2=E[k(X,X')]$ by the reproducing property applied twice. For a characteristic kernel the map $P\mapsto\mu_P$ is injective, so distinct distributions have distinct embeddings and the distance is a metric on distributions.

## Worked example

**Step 1.** Samples $X=\{0,1\}$, $Y=\{0.5,1.5\}$, RBF with $\gamma=1$.
**Step 2.** $E k(X,X')$ averages $k(0,0)=1$, $k(0,1)=0.6065$, $k(1,1)=1$, giving $0.8683$; similarly $0.8683$ for $Y$.
**Step 3.** The cross term averages $k(0,0.5)=0.8825$, $k(0,1.5)=0.3247$, $k(1,0.5)=0.8825$, $k(1,1.5)=0.8825$, giving $0.7431$.

**Answer.** $\mathrm{MMD}^2=0.8683+0.8683-2(0.7431)=0.2504$.

**Check.** The distance is positive because the samples are shifted, and it vanishes when $Y$ is replaced by a copy of $X$.

### Common mistake

using a linear kernel for MMD and concluding two distributions with equal means but different variances are identical.
