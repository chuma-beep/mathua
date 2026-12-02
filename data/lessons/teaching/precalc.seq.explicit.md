# Explicit Formulas for Sequences

## Terms from a formula

An explicit formula gives a term directly from its index.
Substitute n into the formula to get the nth term.
No earlier term is needed.

An explicit formula turns the index into a term without any intermediate steps. This makes it possible to compute a distant term such as a_50 directly. It also makes it easy to test whether a proposed value belongs to the sequence.

## Arithmetic and geometric cases

An arithmetic sequence has a constant difference d.
A geometric sequence has a constant ratio r.
Both can be written as explicit formulas in n.

In an arithmetic sequence each step adds the same number, so the formula is linear in n. In a geometric sequence each step multiplies by the same number, so the formula is exponential in n. Recognising which pattern a list follows usually identifies the formula.

## Comparing with recursion

A recursive rule needs one or more starting terms.
An explicit rule jumps straight to any term.
The two descriptions can define the same sequence.

A recursive definition is convenient for describing how a sequence is built, while an explicit formula is convenient for computing one term. Some sequences have both descriptions and some have only a recursion. Converting between the two is a central skill in precalculus.

## Theorem (an explicit formula determines the sequence it describes)

Suppose a sequence is defined recursively by $a_1 = c$ and $a_{n+1} = a_n + d$ for $n \ge 1$. Then the explicit formula $a_n = c + (n-1)d$ holds for every $n \ge 1$.

## Proof

Induction on $n$. For $n = 1$ the formula gives $c + 0\cdot d = c = a_1$. Assume it holds at $n$; then

$$a_{n+1} = a_n + d = \bigl(c + (n-1)d\bigr) + d = c + nd,$$

which is the formula at $n+1$. By induction the formula holds for all $n \ge 1$. The reverse direction is equally useful: given an explicit formula, the recursion it satisfies is recovered by subtracting consecutive terms.

## Worked example

**Step 1.** Test the explicit formula $a_n = 3n - 5$ on the first terms: $a_1 = -2$, $a_2 = 1$, $a_3 = 4$, $a_4 = 7$.

**Step 2.** Compute consecutive differences: $1 - (-2) = 3$, $4 - 1 = 3$, $7 - 4 = 3$, so the sequence is arithmetic with $d = 3$.

**Step 3.** Recover the recursion: $a_1 = -2$ and $a_{n+1} = a_n + 3$.

**Answer.** The explicit formula $a_n = 3n-5$ and the recursion $a_1 = -2,\ a_{n+1} = a_n + 3$ define the same sequence.

**Check.** Substituting $n+1$ into the explicit formula: $3(n+1) - 5 = 3n - 2 = (3n-5) + 3 = a_n + 3$, exactly the recursion.

### Common mistake

Reading a pattern from four terms and assuming it survives. The terms $2, 4, 8, 16$ suggest $a_n = 2^n$, but the sequence $2, 4, 8, 16, 31$ obeys the same first four terms and a different rule. A pattern is a conjecture until it is proved by induction.
