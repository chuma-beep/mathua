# Arithmetico-geometric series

## The standard form

An arithmetico-geometric series multiplies an arithmetic progression by a geometric one: \(\sum_{n \ge 1} (a + (n-1)d) r^{n-1}\) with \(|r| < 1\). Taking \(a = 1\), \(d = 1\) and \(r = 1/2\) gives \(1 + 1 + 0.75 + 0.5 + \cdots\). The first four terms total 3.25. The ratio \(r\) controls the decay while the arithmetic factor grows, so convergence needs \(|r| < 1\).

## The summation formula

The sum is \(a/(1-r) + dr/(1-r)^2\). With \(a = 1\), \(d = 1\) and \(r = 1/2\) the two parts are 2 and 2, so the total is 4. The partial sums confirm it: after four terms the total is 3.25 and the fifth term 0.3125 lifts it to 3.5625.

## A worked total

A worked total: \(\sum_{n\ge1} n/2^n\). The series is \(\sum n r^n\) with \(r = 1/2\), whose sum is \(r/(1-r)^2 = 0.5/0.25 = 2\). Adding terms gives 1.625 after four and 1.875 after six, so the limit 2 is consistent with both.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Derivation

Let $S=\sum_{n=0}^\infty(a+nd)r^n$ with $|r|<1$. Start from the geometric series

$$\sum_{n=0}^\infty r^n=\frac1{1-r}.$$

Differentiating term by term inside the radius of convergence,

$$\sum_{n=1}^\infty nr^{n-1}=\frac1{(1-r)^2},$$

so

$$\sum_{n=0}^\infty nr^n=\frac{r}{(1-r)^2}.$$

Splitting the original sum gives

$$S=a\sum_{n=0}^\infty r^n+d\sum_{n=0}^\infty nr^n=\frac{a}{1-r}+\frac{dr}{(1-r)^2}.$$

The same result follows without calculus by subtracting $rS$ from $S$: the arithmetic progression differences become a constant, and the remainder is a geometric series. The convergence requires $|r|<1$; at $|r|\ge1$ the terms do not tend to zero. The formula is the generating function of an arithmetic progression and is the standard tool for sums of the form $\sum n r^n$.
