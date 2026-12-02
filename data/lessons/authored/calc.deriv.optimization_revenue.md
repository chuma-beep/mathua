# Optimization: revenue

A revenue problem multiplies price by quantity. A linear demand curve makes revenue a quadratic in price.

## Demand and revenue

Demand \(q=a-bp\) falls as price rises. Revenue is \(R=pq=p(a-bp)\).

The revenue function is a downward parabola in \(p\). Its maximum is at the vertex.

The intercept \(a\) is the quantity demanded at price zero, and \(a/b\) is the price at which demand hits zero.

## The revenue-maximizing price

Differentiate \(R=a p-b p^2\) to get \(a-2bp\). Setting it to zero gives \(p=a/(2b)\).

This price is not necessarily the profit-maximizing price. Revenue ignores cost.

The optimal price is halfway between zero and the price that kills demand.

## Quantity and maximum revenue

Substitute the optimal price into demand to get the quantity. Then multiply price by quantity for revenue.

A price above the optimum leaves money on the table. A price below it sells more units at too low a margin.

The maximum revenue is \(a^2/(4b)\), which can be used as a check.

If demand is \(q=100-2p\), revenue is maximized at \(p=25\). At that price the quantity is 50 and revenue is 1250.

## Theorem (Revenue-maximising price)

Let demand \(q(p)\) be differentiable and positive on an interval. Revenue is \(R(p)=p\,q(p)\), and
\[
R'(p)=q(p)\bigl(1-\varepsilon(p)\bigr),
\]
where \(\varepsilon=-pq'/q\) is the elasticity of demand. An interior revenue maximum therefore occurs where \(\varepsilon(p)=1\), provided \(R'\) changes from positive to negative there.

## Proof

Differentiate the product:
\[
R'=q+pq'=q\left(1+\frac{pq'}{q}\right)=q(1-\varepsilon).
\]
Since \(q>0\), the sign of \(R'\) is the sign of \(1-\varepsilon\). Revenue rises while \(\varepsilon<1\), falls while \(\varepsilon>1\), and is stationary at \(\varepsilon=1\).

## Worked example

For \(q(p)=100-2p\) with \(0<p<50\),
\[
R(p)=100p-2p^2,\qquad R'(p)=100-4p.
\]
The critical price is \(p=25\), giving \(q=50\) and \(R=1250\). At that price \(\varepsilon=-(25/50)(-2)=1\).

**Answer.** The revenue-maximising price is \(p=25\), with quantity \(50\) and revenue \(1250\).

**Check.** \(R''=-4<0\), so \(p=25\) is a maximum. Prices \(20\) and \(30\) both give revenue \(1200\), below \(1250\), as expected from a symmetric quadratic.

### Common mistake

Revenue is not maximised by the highest price: at \(p=49\) the revenue is only \(98\). It is also wrong to maximise \(q(p)\) instead of \(p\,q(p)\), which would push the price to zero.
