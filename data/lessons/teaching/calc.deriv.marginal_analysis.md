# Marginal Analysis

**Marginal analysis:** the use of the derivative of a cost, revenue or profit function to read the rate of change of an economic quantity per additional unit.

## Marginals as derivatives

In economics the marginal cost is the derivative of the total cost with respect to the quantity produced, and the marginal revenue is the derivative of total revenue. These are the rates at which the totals change when one more unit is made or sold, approximated by the derivative. A firm comparing marginal cost with marginal revenue is comparing the derivative of cost with the derivative of revenue, and the profit is maximised where the two marginal rates are equal, because that is where profit stops increasing with quantity.

## Reading the cost curve

A typical cost function has a fixed term and a variable term that grows faster than linearly, so the marginal cost increases with quantity. The marginal cost at a chosen quantity is just the derivative evaluated there, a single arithmetic substitution once the cost function is differentiated. Average cost is the total divided by the quantity, and the average cost is minimised where it equals the marginal cost, a fact that follows from differentiating the quotient. Marginal and average cost therefore answer different questions about the same curve.

## Elasticity and decisions

Marginal reasoning extends to elasticity, the proportional change in demand per proportional change in price, which is built from derivatives of the demand function. A decision to produce one more unit is worthwhile when the marginal revenue exceeds the marginal cost, and the point of equality is the profit-maximising quantity. Because these are derivative conditions, they find interior optima, and the endpoints of the feasible range must be checked separately, exactly as in any optimisation problem.

## Theorem (Marginal cost and the exact increment)

Let \(C(q)\) be a differentiable cost function. The marginal cost at \(q\) is \(C'(q)\). The exact cost of producing one more unit is
\[
C(q+1)-C(q)=\int_{q}^{q+1}C'(t)\,dt,
\]
so \(C'(q)\) is the marginal cost only as an approximation, exact when \(C\) is linear on \([q,q+1]\).

## Proof

By the fundamental theorem of calculus, \(C(q+1)-C(q)=\int_{q}^{q+1}C'(t)\,dt\). If \(C'\) is constant on the interval the integral equals \(C'(q)\). Otherwise the mean value theorem for integrals gives \(C(q+1)-C(q)=C'(c)\) for some \(c\in(q,q+1)\), so the increment is a marginal cost at an interior point, not necessarily at \(q\).

## Worked example

For \(C(q)=0.01q^2+5q+200\), the marginal cost at \(q=100\) is \(C'(100)=0.02(100)+5=7\). The exact increment is
\[
C(101)-C(100)=7.01.
\]
The linear approximation \(C(100)+7\cdot 1\) understates the true cost by \(0.01\).

**Answer.** Marginal cost \(7\), exact increment \(7.01\), and the approximation error is \(0.01\).

**Check.** The error equals \(\frac{1}{2}C''(100)=\frac{1}{2}(0.02)=0.01\), which matches the second-order Taylor term for a step of one unit.

### Common mistake

Marginal cost is not average cost. At \(q=100\) the average cost is \(C(100)/100=1205/100=12.05\), well above the marginal cost \(7\). A second error is to treat \(C'(q)\) as the exact cost of the next unit when the cost curve bends.
