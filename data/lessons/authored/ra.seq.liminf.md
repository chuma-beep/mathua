# The limit inferior of a sequence

The limit inferior is the smallest value that a subsequence can approach. It is the mirror image of the limit superior.

## Subsequential limits

The limit inferior is the infimum of all subsequential limits. Every convergent subsequence contributes one candidate. The smallest candidate is the limit inferior. For a convergent sequence it agrees with the ordinary limit. Equivalently, it is the limit of the tail infima: \(\liminf a_n = \sup_{n\ge1}\inf_{k\ge n} a_k\). Each tail infimum can only increase, and its limit is the smallest value the sequence approaches infinitely often.

## The smallest cluster point

For a sequence with even constant A and odd constant B, the limit inferior is the smaller of A and B. A shift by C adds C to that value. The comparison between the two subsequences is unchanged.

## Convergent sequences and shifts

A convergent sequence has equal limit superior and limit inferior. If the sequence is shifted, both limits shift by the same amount. The difference between the two is a measure of oscillation, and a shift does not change that difference.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Liminf, limsup and convergence)

For a bounded sequence, $\liminf x_n \le \limsup x_n$, and the sequence converges if and only if the two are equal, in which case the common value is the limit.

## Proof

Write $i_n = \inf_{k \ge n} x_k$ and $s_n = \sup_{k \ge n} x_k$. Since $i_n \le s_n$ for every $n$ and both are monotone with $i_n$ nondecreasing and $s_n$ nonincreasing, passing to limits gives $\liminf \le \limsup$. If $x_n \to L$ then for large $n$ all terms lie in $(L - \varepsilon, L + \varepsilon)$, so $L - \varepsilon \le i_n \le s_n \le L + \varepsilon$, forcing both to equal $L$. Conversely if $i_n, s_n \to L$ then $i_n \le x_n \le s_n$ and the squeeze theorem gives $x_n \to L$.

## Worked example

Decide convergence of $x_n = \frac{(-1)^n}{n} + \frac{1}{n^2}$.

**Step 1.** $|x_n| \le 1/n + 1/n^2 \to 0$, so the sequence is squeezed to $0$.

**Step 2.** The tail infima are $-\frac{1}{n} + \frac{1}{n^2}$ up to parity, tending to $0$.

**Step 3.** The tail suprema are $\frac{1}{n} + \frac{1}{n^2}$, also tending to $0$.

**Answer.** $\liminf = \limsup = 0$, so $x_n \to 0$.

**Check.** $x_{10} = 0.1 + 0.01 = 0.11$ and $x_{11} = -0.0909\ldots + 0.00826 = -0.0826$, both within $0.12$ of $0$, consistent with the squeeze.

### Counterexample

Equality of liminf and limsup is not automatic for bounded sequences. For $x_n = (-1)^n$ the tail infima are $-1$ and the tail suprema are $1$ for every $n$, so $\liminf = -1 < 1 = \limsup$ and the sequence diverges. The gap between them measures exactly the oscillation that convergence forbids.
