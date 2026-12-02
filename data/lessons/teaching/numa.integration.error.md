# Error Bounds for Quadrature

**Quadrature error:** the difference between a rule's estimate and the true integral, governed by the width of the pieces and the size of the relevant derivative.

## Where the error comes from

A quadrature rule is exact for polynomials up to some degree, and its error is the first term it cannot capture. For the trapezoid rule that is the second derivative times the cube of the width, and for Simpson's rule the fourth derivative times the fourth power of the width. The derivative tells you how curved the integrand is, and the width tells you how well the rule follows it.

## Worked: halving the width

The composite trapezoid error is proportional to the square of the width, so halving every subinterval reduces the error by a factor of four. The composite Simpson error is proportional to the fourth power of the width, so halving it divides the error by sixteen. These ratios are the quickest way to check that a computation is behaving as its theory predicts.

## Using the bounds in practice

The bounds need a bound on a derivative, which is often the hard part. When the derivative is unknown one compares two estimates at different widths and uses their difference as a practical error estimate. This is the idea behind Romberg integration and behind every adaptive routine.

## Theorem (error estimation by halving)

If a rule of order $p$ has values $I_h$ and $I_{h/2}$, then $I-I_{h/2}\approx\frac{I_{h/2}-I_h}{2^p-1}$, so the difference between successive refinements estimates the remaining error and is a practical stopping test.

## Proof

Write $I_h=I+ch^p$ and $I_{h/2}=I+c(h/2)^p$. Subtracting, $I_{h/2}-I_h=c h^p(2^{-p}-1)$, so $ch^p=\frac{I_{h/2}-I_h}{2^{-p}-1}$, and therefore $I-I_{h/2}=-c(h/2)^p=-\frac{I_{h/2}-I_h}{2^p-1}$. The neglected higher-order terms are $O(h^{p+1})$ in the trapezoid case, which is far smaller than the estimate.

## Worked example

**Step 1.** For $\int_0^1e^x\,dx$ we have $T_2=1.75393$ and $T_4=1.72722$, $p=2$.
**Step 2.** The estimate is $(1.72722-1.75393)/3=-0.00890$.
**Step 3.** The true error of $T_4$ is $1.72722-1.71828=0.00894$.

**Answer.** estimate $0.00890$ against a true error $0.00894$, a $0.5\%$ discrepancy.

**Check.** The estimate improves on refinement because the neglected term is $O(h^4)$, and using it corrects $T_4$ to $1.71832$.

### Common mistake

comparing $I_h$ with $I_{h/2}$ and declaring convergence when the difference is small, without dividing by $2^p-1$ to see the actual error size.
