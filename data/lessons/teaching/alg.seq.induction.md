# Proof by Induction

**Mathematical induction:** a proof technique that establishes a statement for all positive integers by proving a base case and a step from each integer to the next.

## The two parts

An induction proof has a base case, which shows the statement holds for the first integer, and an induction step, which shows that if the statement holds for some integer then it holds for the next. Together they form an unbroken chain: the base case starts it and the step carries it forward, so every integer at or above the base is covered. Both parts are required, and either one alone proves nothing.

## Structuring the step

The induction step begins with an assumption, called the induction hypothesis, that the statement is true for a particular n. The work is then to show the statement for n plus one using that assumption, usually by writing the n-plus-one case in a form that contains the n case and replacing it with the assumed value. Keeping the assumption visible while manipulating the larger case is the skill the technique teaches.

## Beyond the simple form

Variants relax the two parts without changing the idea. Strong induction assumes the statement for every integer up to n rather than only n, which is needed when the next case depends on several earlier ones. Starting the base case later allows a statement to hold from some integer onwards rather than from one, and it is exactly what a statement false at the start requires.

## Theorem (the principle of mathematical induction)

If a statement $P(n)$ satisfies $P(1)$ and, for every $k\ge1$, $P(k)$ implies $P(k+1)$, then $P(n)$ holds for every positive integer $n$.

## Proof

Suppose some $n$ fails and let $m$ be the least such. Since $P(1)$ holds, $m>1$, so $m-1\ge1$ and $P(m-1)$ holds by minimality. The inductive step then gives $P(m)$, a contradiction. Hence no failure exists, which is the well-ordering of the positive integers.

## Worked example

Prove $\sum_{k=1}^n k^2=\dfrac{n(n+1)(2n+1)}6$.

**Step 1.** Base: $n=1$ gives $1=1\cdot2\cdot3/6=1$.

**Step 2.** Assume the formula at $n$; add $(n+1)^2$: $\frac{n(n+1)(2n+1)}6+(n+1)^2$.

**Step 3.** Factor $(n+1)$: $\frac{(n+1)\bigl(n(2n+1)+6(n+1)\bigr)}6=\frac{(n+1)(n+2)(2n+3)}6$.

**Answer.** The last expression is the formula at $n+1$, so induction closes.

**Check.** At $n=2$ the formula gives $5$ and $1+4=5$.

### Common mistake

Using the statement to be proved inside the inductive step without saying so, or omitting the base case.
