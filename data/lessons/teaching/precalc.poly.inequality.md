# Polynomial and Rational Inequalities

**Sign analysis:** A polynomial or rational expression can change sign only at its zeros and at values where it is undefined. Mark those points on a number line, test one value in each interval, and read off where the inequality holds.

## Signs between the roots

For a product of linear factors, each factor changes sign at its root. Between two simple roots the product has one sign, and outside them the other. A repeated root does not change the sign, which is why multiplicity matters.

## Worked: a quadratic inequality

1. Solve $(x-1)(x-3) < 0$.
2. The roots are 1 and 3; testing $x = 2$ gives $(1)(-1) = -1 < 0$.
3. So the solution is the open interval $(1,3)$, of width 2.

## Rational inequalities and excluded values

For a rational inequality, the denominator's zeros are excluded even when the inequality is non-strict. The sign chart then uses both the numerator's and the denominator's zeros. For example, $(x-1)/(x-3) > 0$ is positive outside the roots, on $(-\infty,1) \cup (3,\infty)$, and $x = 3$ is never in the solution set.

## Theorem (polynomial inequalities are solved by sign charts)

For a polynomial $p$ with real coefficients, the solution set of $p(x)>0$ is the union of those intervals between consecutive real roots on which $p$ is positive, and $p(x)<0$ the union of the others. Roots themselves are included only for $\ge$ and $\le$.

## Proof

By the factorisation theorem, $p$ is a nonzero constant times a product of powers of $(x-r_i)$ and irreducible quadratics. The quadratics are always positive, so the sign of $p$ is the sign of the product of the linear factors, which is constant on each interval between consecutive roots and flips only at odd-multiplicity roots. Continuity then forces $p=0$ at each root.

## Worked example

**Step 1.** Solve $x^2-x-6<0$.

**Step 2.** Factor: $(x-3)(x+2)<0$.

**Step 3.** Roots are $-2$ and $3$; test $x=0$: $(-3)(2)=-6<0$.

**Step 4.** The product is negative exactly between the roots, so the solution is $-2<x<3$.

**Answer.** $(-2,3)$.

**Check.** At $x=2$: $(2-3)(2+2)=-4<0$; at $x=4$: $(1)(6)=6>0$.

### Common mistake

Writing the solution outside the roots for a positive leading coefficient. A positive quadratic opens upward, so it is negative between its roots, not outside them.
