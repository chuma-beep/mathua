# Markov's Inequality

**Markov's inequality:** If $X$ is nonnegative, then $P(X \ge a) \le E[X]/a$ for every positive $a$.

## A bound from the mean

On the event that $X$ is at least $a$, the variable itself is at least $a$, so its contribution to the expectation is at least $a$ times the probability of that event. Since the rest of the expectation is nonnegative, the whole expectation is at least that contribution. Dividing by $a$ gives the bound. Only nonnegativity and a finite mean are needed.

## Worked: an application

A nonnegative variable has mean ten. Markov's inequality bounds $P(X \ge 25)$ by $10/25 = 0.4$. The bound is valid for every distribution with that mean, which makes it a useful first estimate when the shape is unknown. It is the ancestor of the second-moment bounds such as Chebyshev's inequality.

## Why it is loose

Markov's inequality ignores everything except the mean, so it cannot be sharp for all distributions at once. For a variable that is often zero and occasionally large, the bound can be close to the truth; for a variable concentrated near its mean it is far too generous. Its value is not accuracy but universality, and it is the first step of many stronger inequalities.

## Theorem (Markov's inequality)

Let \(X\) be a non-negative random variable with finite mean. For every \(a>0\),
\[
P(X\ge a)\le\frac{\mathbb{E}[X]}{a}.
\]
The inequality needs non-negativity; for a signed variable it is applied to \(|X|\) or to a suitable power.

## Proof

On the event \(\{X\ge a\}\) we have \(X\ge a\), and on its complement \(X\ge0\). Hence everywhere
\[
X\ge a\,1_{\{X\ge a\}} .
\]
Taking expectations preserves the inequality because both sides are non-negative, so
\[
\mathbb{E}[X]\ge a\,P(X\ge a).
\]
Dividing by \(a>0\) gives the result.

### Common mistake

Markov's inequality is not valid for a variable that can be negative. For \(X\) uniform on \([-1,1]\), the mean is zero, and the bound would say \(P(X\ge0)\le0\), while the true value is \(1/2\). Apply the inequality to \(|X|\) or to \(X^2\) instead, which is how Chebyshev's inequality is derived.
