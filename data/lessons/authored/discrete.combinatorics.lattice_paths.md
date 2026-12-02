# Lattice paths

## Shortest paths on a grid

A shortest path from \((0,0)\) to \((m,n)\) that steps only right and up uses exactly \(m\) right steps and \(n\) up steps, in some order. Choosing which of the \(m+n\) positions hold the right steps determines the path, so the number is

\[\binom{m+n}{m}.\]

To \((3,2)\) there are \(\binom{5}{3} = 10\) paths.

## Words and paths

The same count is the number of words with \(m\) of one letter and \(n\) of another, which is the simplest case of the multinomial coefficient. The correspondence between paths and words is what makes lattice paths the usual model for a counting problem that looks geometric.

## Paths that stay on one side

If a path may not cross the diagonal, the count changes from a binomial coefficient to a Catalan number: the paths from \((0,0)\) to \((n,n)\) that never rise above the diagonal are the \(n\)th Catalan number, by the reflection principle. That is the same reflection that counts balanced strings of parentheses, seen as a picture rather than as a word.

## Theorem (lattice path count)

The number of monotone lattice paths from $(0,0)$ to $(m,n)$ using only right and up steps is $\binom{m+n}{m}$.

## Proof

Every such path has exactly $m$ right steps and $n$ up steps, in some order, so it corresponds to a word of length $m+n$ with $m$ letters $R$ and $n$ letters $U$. Choosing the positions of the $m$ right steps determines the word, giving $\binom{m+n}{m}$ paths.

## Worked example

Count the paths from $(0,0)$ to $(5,3)$ that avoid the point $(2,2)$.

**Step 1.** Total paths: $\binom{8}{5}=56$.

**Step 2.** Paths through $(2,2)$: $\binom{4}{2}=6$ ways to reach it, times $\binom{4}{3}=4$ ways to finish, so $24$.

**Step 3.** Subtract: $56-24=32$.

**Answer.** 32 paths avoid $(2,2)$.

**Check.** The reverse count agrees: paths through $(2,2)$ are $6\cdot 4=24$, and $24+32=56$ recovers the total.

### Common mistake

Forgetting that a path is determined by one letter's positions and writing $\binom{m+n}{m}\binom{m+n}{n}$, which squares the count: for $(5,3)$ that gives 3136 instead of 56.
