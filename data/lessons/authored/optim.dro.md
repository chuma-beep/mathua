# Distributionally robust optimisation

Distributionally robust optimisation minimises the expected loss against a set of distributions around an empirical one. The adversary chooses a distribution rather than a point, which captures ambiguity in the sample.

## The ambiguity set

The set is defined by a divergence, a moment condition or a Wasserstein ball around the empirical measure. Its radius controls how much the adversary can move probability mass.

## The dual form

For a divergence ball the inner maximisation has a closed dual, and the worst-case risk becomes a regularised empirical risk. The regulariser penalises large losses rather than large parameters.

## The interpretation

The method sits between empirical risk minimisation and robust optimisation: it is less pessimistic than a worst-case point model and more conservative than the sample average.

To check your understanding, choose a divergence ball, derive the closed dual and place it between ERM and robust.

A distributionally robust objective is empirical risk with an adversarial reweighting, and the ambiguity radius is the dial between average and worst case.

## Worked example

The data distribution puts mass \(\tfrac12\) at \(0\) and \(\tfrac12\) at \(2\). The loss is \((\theta - z)^2\), and the ambiguity set is the Wasserstein-1 ball of radius \(\rho = 0.5\) around the empirical distribution.

**Step 1.** The worst admissible distribution moves each atom outward by \(0.5\), giving masses at \(-0.5\) and \(2.5\), because that maximises the spread around any \(\theta\) near the centre.

**Step 2.** The worst-case risk is \(\tfrac12(\theta + 0.5)^2 + \tfrac12(\theta - 2.5)^2\).

**Step 3.** Minimising gives \(\theta = \tfrac12(-0.5 + 2.5) = 1\), the midpoint, with value \(\tfrac12(1.5)^2 + \tfrac12(1.5)^2 = 2.25\).

**Step 4.** The non-robust fit would be \(\theta = 1\) as well, because the mean is unchanged by symmetric outward shifts.

**Answer.** \(\theta^\star = 1\) with worst-case risk \(2.25\), against the nominal risk \(1\) at the same \(\theta\).

**Check.** Evaluating the nominal risk at \(\theta = 1\) gives \(\tfrac12(1)^2 + \tfrac12(1)^2 = 1\), so the robustness costs \(1.25\) in worst-case risk with no change in the estimate.

## Derivation

Distributionally robust optimisation replaces the expectation over the empirical distribution by a maximum over an ambiguity set:
\[
\min_\theta\ \max_{Q \in \mathcal{P}}\ \mathbb{E}_Q[\ell(\theta, Z)] .
\]
For a Wasserstein ball the inner problem has a dual representation, \(\sup_Q \mathbb{E}_Q[\ell] = \mathbb{E}_P[\ell] + \rho \cdot \mathrm{Lip}(\ell)\), for a Lipschitz loss, so the robust objective adds a penalty proportional to the loss's Lipschitz constant. For a quadratic loss the shift is exactly the radius, which is why the risk grows quadratically in \(\rho\). The size of \(\rho\) sets the price of robustness and should reflect the amount of distribution shift the application expects.

### Common mistake

Choosing \(\rho\) large enough to make every distribution admissible. The robust objective then becomes the worst loss over the whole support, which is dominated by outliers and carries no information about the data.
