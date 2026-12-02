# The p-adic numbers

The p-adic numbers complete the rationals with respect to the p-adic valuation. Their expansions run in powers of p.

## Valuation

The valuation of \(p^k\) is \(k\), and the valuation of a unit is zero.

## Expansions

A p-adic integer has a base-p expansion with digits from zero to p-1.

## Residue field

Reducing modulo p gives the residue field with p elements.

To check your understanding, factor out p, write base p and reduce modulo p.

The p-adic numbers are the completion that records divisibility by p.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (The $p$-adic absolute value and Ostrowski)

On $\mathbb{Q}$ define $|x|_p = p^{-v_p(x)}$ with $v_p$ the exponent of $p$ in $x$. This is a non-Archimedean absolute value satisfying the ultrametric inequality $|x + y|_p \le \max(|x|_p, |y|_p)$. By Ostrowski's theorem every nontrivial absolute value on $\mathbb{Q}$ is equivalent to the usual one or to some $|\cdot|_p$.

## Proof

The ultrametric inequality reduces to the statement that $v_p(x+y) \ge \min(v_p(x), v_p(y))$, which holds because a factor $p^k$ dividing both terms divides the sum. Completing $\mathbb{Q}$ with respect to $|\cdot|_p$ gives $\mathbb{Q}_p$ as the set of series $\sum_{n \ge n_0} a_n p^n$ with $a_n \in \{0,\ldots,p-1\}$, since Cauchy sequences are exactly those whose successive differences have increasing $p$-adic valuation. Ostrowski's theorem classifies the absolute values by analysing the value at a prime.

## Worked example

Compute $|6|_2$, $|6|_3$ and $|6|_5$.

**Step 1.** $v_2(6) = 1$, so $|6|_2 = 1/2$.

**Step 2.** $v_3(6) = 1$, so $|6|_3 = 1/3$.

**Step 3.** $v_5(6) = 0$, so $|6|_5 = 1$.

**Answer.** $|6|_2 = 1/2$, $|6|_3 = 1/3$, $|6|_5 = 1$.

**Check.** The product formula $\prod_p |6|_p \cdot |6| = \frac12\cdot\frac13\cdot6 = 1$ holds, as it does for every rational.

### Counterexample

The $p$-adic absolute value is not Archimedean, so familiar bounds fail. In $\mathbb{Q}_p$ the sequence $p^n$ tends to $0$ while $n$ does not, and $\sum p^n$ converges even though the terms do not tend to zero in the usual sense — they do tend to zero $p$-adically, which is what matters. Any argument importing the Archimedean triangle inequality into $\mathbb{Q}_p$ breaks at the ultrametric step.
