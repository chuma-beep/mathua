# Elasticity of demand

Elasticity measures the percentage change in demand for a one-percent change in price. It is a dimensionless ratio built from the derivative of the demand function.

## The elasticity formula

For demand q as a function of price p, elasticity is the price divided by the quantity times dq over dp. The sign is often omitted when speaking about magnitude. A power demand q equal to a p to the minus k has constant elasticity k.

## Elastic, inelastic and unit

Demand is elastic when the elasticity magnitude is greater than 1. It is inelastic when the magnitude is less than 1 and unit elastic when it equals 1. The labels describe how strongly quantity responds to price.

## Elasticity and revenue

Revenue is price times quantity. Its derivative with respect to price is positive when demand is inelastic and negative when demand is elastic. Unit elasticity is the boundary where revenue stops rising.

Practice connects the three sections: state the relation, carry out the computation and interpret the result. A second method is a useful check when one is available.

## Theorem (Elasticity of demand)

Let demand \(q(p)>0\) be differentiable. The price elasticity of demand is
\[
\varepsilon(p)=-\frac{p}{q(p)}\,q'(p).
\]
It satisfies the first-order approximation
\[
\frac{\Delta q}{q}\approx -\varepsilon(p)\,\frac{\Delta p}{p},
\]
so a one percent rise in price changes demand by about \(-\varepsilon\) percent. Demand is elastic when \(\varepsilon>1\), inelastic when \(\varepsilon<1\) and unit elastic when \(\varepsilon=1\).

## Proof

The relative change of a positive differentiable quantity is
\[
\frac{q(p+\Delta p)-q(p)}{q(p)}=\frac{q'(p)}{q(p)}\Delta p+o(\Delta p)
=-\varepsilon(p)\frac{\Delta p}{p}+o(\Delta p).
\]
Dividing by \(\Delta p/p\) and letting \(\Delta p\to 0\) gives the stated approximation. The revenue \(R(p)=p\,q(p)\) has derivative \(R'=q+pq'=q(1-\varepsilon)\), so revenue rises with price exactly when \(\varepsilon<1\).

## Worked example

For \(q(p)=100-2p\) at \(p=20\) we have \(q=60\) and \(q'=-2\). Hence
\[
\varepsilon(20)=-\frac{20}{60}(-2)=\frac{2}{3}.
\]
A one percent price increase lowers demand by about \(0.67\) percent.

**Answer.** \(\varepsilon(20)=2/3\), so demand is inelastic at that price.

**Check.** Revenue is \(R=p(100-2p)=100p-2p^2\), so \(R'(20)=100-80=20>0\). Inelastic demand and rising revenue agree, as the formula \(R'=q(1-\varepsilon)\) predicts.

### Common mistake

Elasticity is not the slope \(q'(p)\). The slope of \(q=100-2p\) is \(-2\) at every price, while the elasticity changes with \(p\); at \(p=40\) it equals \(4\), which is elastic. A second error is dropping the minus sign and then misreading inelastic demand as elastic.
