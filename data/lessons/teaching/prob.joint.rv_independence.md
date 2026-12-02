# Independent Random Variables

**Independence:** two random variables are independent when their joint distribution factors into the product of their marginals everywhere, and only then.

## The factorisation

Independence means $p(x, y) = p_X(x) p_Y(y)$ at every pair, with the same statement for densities. Equivalently, the events that $X$ lies in a set and $Y$ lies in another are independent for every choice of the two sets. The joint law is then fully reconstructed from the two margins.

## Worked: expectations factor

For independent variables the expectation of a product splits, $E[XY] = E[X]E[Y]$, because the double sum factorises. Two independent Bernoulli variables with success probability one half each have $E[XY] = 0.25$ and hence zero covariance. Independence is the hypothesis that makes many expectations collapse into products.

## Stronger than uncorrelatedness

Zero covariance does not imply independence. If $X$ is equally likely to be plus one or minus one and $Y$ is the square of $X$, the covariance is zero because the product averages out, yet $Y$ is a deterministic function of $X$, so the two are as dependent as two variables can be. Independence is a statement about the whole joint law, not just its second moments.

## Theorem (Independence is factorisation of the joint density)

Let \(X\) and \(Y\) have joint density \(f_{X,Y}\) and marginals \(f_X\), \(f_Y\). Then \(X\) and \(Y\) are independent if and only if
\[
f_{X,Y}(x,y)=f_X(x)f_Y(y)
\]
for almost every \((x,y)\).

## Proof

If \(X\) and \(Y\) are independent, then for every rectangle \(A\times B\),
\[
P(X\in A,\ Y\in B)=P(X\in A)P(Y\in B)=\int_Af_X(x)\,dx\int_Bf_Y(y)\,dy=\iint_{A\times B}f_X(x)f_Y(y)\,dx\,dy .
\]
The rectangle probabilities determine the joint law, so the joint density is \(f_Xf_Y\) almost everywhere.

Conversely, if the joint density factorises, then for every rectangle
\[
P(X\in A,\ Y\in B)=\iint_{A\times B}f_X(x)f_Y(y)\,dx\,dy=P(X\in A)P(Y\in B).
\]
Finite unions of rectangles generate the product sigma-algebra, so the product rule holds for all product events, which is the definition of independence.

### Common mistake

Zero correlation does not imply independence for general joint densities. Let \(X\) be uniform on \([-1,1]\) and let \(Y=X^2\). Then \(\mathrm{Cov}(X,Y)=\mathbb{E}[X^3]=0\), but \(Y\) is a deterministic function of \(X\), so the joint density is supported on a curve and does not factorise. The implication does hold for jointly Gaussian variables, which is a special property of that family.
