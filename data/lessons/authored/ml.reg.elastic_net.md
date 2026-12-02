# Elastic net

Elastic net studies elastic net combines L1 and L2 penalties so that selection and shrinkage happen together. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The mixing denominator

The mixing denominator starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The soft threshold

The soft threshold carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The combined penalty

The combined penalty interprets the result and checks it against the definition. Compare with a second example and state what the answer means in elastic net.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (the elastic net mixes the two penalties)

Minimising $\|Xw-y\|^2+\lambda_1\|w\|_1+\lambda_2\|w\|^2$ selects variables like the lasso while stabilising the solution like ridge; with correlated features it tends to include or exclude a group of them together.

## Proof

The objective is strictly convex when $\lambda_2>0$, which makes the solution unique even when $X^{\mathsf T}X$ is singular, unlike the lasso. For a group of perfectly correlated features the lasso picks one arbitrarily, while the strictly convex quadratic term shares the weight among them, which is the grouping effect. The L1 term still produces exact zeros for sufficiently small coefficients.

## Worked example

**Step 1.** Two identical features with $\rho_1=\rho_2=3$ and $\|x\|^2=1$, penalties $\lambda_1=\lambda_2=1$.
**Step 2.** By symmetry $w_1=w_2=w$; the objective is $4w^2-12w+2|w|$, minimised at $w=1.25$.
**Step 3.** The lasso with the same data puts all the weight on one feature, giving $(2,0)$.

**Answer.** elastic net shares the weight as $(1.25,1.25)$; the lasso gives $(2,0)$.

**Check.** The elastic-net total weight $2.5$ exceeds the lasso's $2$ because the quadratic term shrinks each coordinate less sharply once both are active.

### Common mistake

tuning $\lambda_1$ and $\lambda_2$ independently on the same validation set and reporting the best of many combinations; the score is then optimistically biased.
