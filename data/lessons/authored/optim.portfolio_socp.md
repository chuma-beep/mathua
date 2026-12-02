# Portfolio selection as a cone program

A portfolio problem trades expected return against a risk measured by a norm. When the risk is a standard deviation the model is a second-order cone program.

## Risk as a norm

The covariance matrix supplies a square root, and the risk of a weight vector is the norm of its transformed version. Fixing a risk budget therefore fixes a norm bound.

## The return constraint

The expected return is a linear function of the weights. Requiring a minimum return adds one linear row to the same cone program.

## The efficient frontier

Sweeping the risk budget traces the frontier. Each point on it is the best return available at that risk, which is what makes the curve useful.

To check your understanding, multiply the weights by the covariance square root, multiply the weights by expected returns and compare risk at equal return.

The weights must sum to one, so the model carries an equality row as well as the cone. The frontier starts at the minimum-risk portfolio and rises from there.

## Worked example

Two assets with volatilities \(0.20\) and \(0.10\), zero correlation, expected returns \(8\%\) and \(5\%\). Weights are non-negative and sum to one, and the target return is \(6\%\).

**Step 1.** The return constraint is \(0.08w_1 + 0.05w_2 \ge 0.06\) with \(w_2 = 1 - w_1\), so \(0.03w_1 + 0.05 \ge 0.06\), giving \(w_1 \ge \tfrac13\).

**Step 2.** Risk is \( \sqrt{0.04w_1^2 + 0.01w_2^2} \), which increases in \(w_1\) on \([0,1]\) because the first asset is the riskier one.

**Step 3.** The minimum-risk feasible weight is therefore the smallest allowed, \(w_1 = 1/3\), \(w_2 = 2/3\).

**Step 4.** Risk is \(\sqrt{0.04/9 + 0.01 \cdot 4/9} = \sqrt{0.08/9} \approx 0.0943\).

**Answer.** \(w = (1/3, 2/3)\), risk about \(9.43\%\), return exactly \(6\%\).

**Check.** The weighted return is \(0.08(1/3) + 0.05(2/3) = 0.0267 + 0.0333 = 0.06\). The variance \(0.04/9 + 0.04/9 = 0.00889\) gives the same standard deviation.

## Derivation

With covariance \(\Sigma = LL^\top\) the risk constraint \(\sqrt{w^\top \Sigma w} \le \sigma\) is \(\|L^\top w\| \le \sigma\), a second-order cone. The full Markowitz problem
\[
\min\ w^\top \Sigma w \quad \text{s.t.}\quad \mu^\top w \ge r,\ \mathbf{1}^\top w = 1,\ w \ge 0
\]
is a convex QP and hence an SOCP by the epigraph rewrite. The efficient frontier is the lower boundary of the set of attainable \((\text{risk}, \text{return})\) pairs, and each point on it is one cone program with a different \(r\).

### Common mistake

Maximising return and then subtracting a risk penalty with an arbitrary coefficient, which only samples one point of the frontier. A target return, or a risk budget, states the trade-off explicitly and yields the whole frontier as the parameter varies.
