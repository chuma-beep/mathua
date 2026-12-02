# Convergence of Sequences

**Convergence:** a sequence converges to L when, beyond some position, every term lies within any prescribed positive distance of L; L is then the limit of the sequence.

## The epsilon definition

A sequence converges to L when for every positive epsilon there is a positive integer N such that every term from position N onward is within epsilon of L. The order of the quantifiers matters: epsilon is chosen first and by an adversary, and N may depend on epsilon. The definition does not say how fast the terms approach L, only that they eventually stay close. A sequence that does not converge is divergent, and divergence includes both escape to infinity and endless oscillation.

## Worked: a ratio of polynomials

Consider the term formed by a n plus b over c n plus d, with c nonzero. Divide numerator and denominator by n, which does not change the fraction but reveals its tail: the constant terms contribute b over n and d over n, both of which shrink to zero, leaving the ratio a over c. So the limit is the ratio of the leading coefficients, whatever the constants. The constants b and d affect how soon the terms are close, but not where they settle.

## Uniqueness and boundedness

A sequence has at most one limit, because two different limits would each have to keep the tail close while the two neighbourhoods are disjoint. Every convergent sequence is bounded, since the tail stays near the limit and only finitely many earlier terms remain. The converse fails: alternating between minus one and one is bounded but not convergent, because the tail never settles. Boundedness is necessary for convergence but not sufficient, and the missing ingredient is that the terms must stop wandering.

## Theorem (Limits are unique)

If a sequence $(x_n)$ converges to $L$ and to $M$, then $L = M$.

## Proof

Let $\varepsilon > 0$. Choose $N_1$ with $|x_n - L| < \varepsilon/2$ for $n \ge N_1$ and $N_2$ with $|x_n - M| < \varepsilon/2$ for $n \ge N_2$. For $n \ge \max(N_1, N_2)$ the triangle inequality gives $|L - M| \le |L - x_n| + |x_n - M| < \varepsilon$. Since $\varepsilon > 0$ was arbitrary and $|L - M| \ge 0$, the only possibility is $|L - M| = 0$.

## Worked example

Show $x_n = (2n+1)/(n+3) \to 2$.

**Step 1.** Compute $x_n - 2 = (2n + 1 - 2n - 6)/(n+3) = -5/(n+3)$.

**Step 2.** So $|x_n - 2| = 5/(n+3)$.

**Step 3.** Given $\varepsilon > 0$, $5/(n+3) < \varepsilon$ once $n > 5/\varepsilon - 3$.

**Answer.** $x_n \to 2$, with $N = \lceil 5/\varepsilon \rceil$ sufficient.

**Check.** At $n = 997$, $x_n = 1995/1000 = 1.995$ and $|1.995 - 2| = 0.005 = 5/1000$, matching the formula.

### Counterexample

Boundedness is not convergence: $x_n = (-1)^n$ is bounded by $1$ and has no limit. Taking $\varepsilon = 1$, any candidate $L$ would need all sufficiently large terms within $1$ of $L$, but consecutive terms differ by $2$, so the odd and even subsequences force two different limits. Uniqueness of the limit is what forbids this, and the sequence is the standard witness.
