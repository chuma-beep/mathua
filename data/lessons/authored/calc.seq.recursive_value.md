# Recursive sequences

## Defined by what each term does

A recursive sequence states a first term and a rule that turns each term into the next. That is a complete definition: given the start and the rule, every later term is forced, though reaching one means walking through the terms before it.

The rule is usually written with the next index on the left, since it describes a step rather than a value.

## Iterating

To find a term far along, apply the rule that many times. The arithmetic is repetitive and exact, and a table of the intermediate terms is the natural record of it.

For an affine rule, where each term is a multiple of the previous one plus a constant, the growth is geometric after a shift, which is why the terms can become large quickly.

## Closed forms and recursion

Some recursive sequences have a closed form that gives a term directly, and finding it is a separate problem. The recursion is the definition; the closed form is a convenience, and not every recursion has one.

When the closed form is unknown, iterating is still a complete answer, which is why recursive definitions are useful in computing even when the mathematics prefers a formula.

## Theorem (monotone convergence for recursive sequences)

If a sequence is defined by $a_{n+1} = g(a_n)$ with $g$ continuous, and it is bounded and monotone, then it converges, and its limit $L$ satisfies $L = g(L)$.

## Proof

A bounded monotone sequence converges by the completeness of the reals: the supremum of an increasing bounded sequence is its limit. Since $g$ is continuous, $a_{n+1} = g(a_n)$ passes to the limit, giving $L = g(L)$. This turns the problem of finding the limit into solving a fixed-point equation, with the monotonicity and boundedness supplying the existence that the equation alone does not.

## Worked example

Let $a_1 = \sqrt2$ and $a_{n+1} = \sqrt{2 + a_n}$. Find the limit.

**Step 1.** Show boundedness above by $2$: $a_1 = 1.4142 < 2$, and if $a_n < 2$ then $a_{n+1} = \sqrt{2 + a_n} < \sqrt4 = 2$.

**Step 2.** Show monotonicity: $a_{n+1}^2 - a_n^2 = 2 + a_n - a_n^2 = (2 - a_n)(1 + a_n) > 0$ because $a_n < 2$, so $a_{n+1} > a_n$.

**Step 3.** By monotone convergence the limit $L$ exists, and continuity gives $L = \sqrt{2 + L}$.

**Step 4.** Squaring: $L^2 = 2 + L$, so $L^2 - L - 2 = 0$ and $L = 2$ or $L = -1$; the terms are positive, so $L = 2$.

**Answer.** $L = 2$.

**Check.** Numerically $a_1 = 1.41421$, $a_2 = 1.84776$, $a_3 = 1.96157$, $a_4 = 1.99037$, $a_5 = 1.99759$; the error roughly quarters each step because $g'(2) = 1/(2\sqrt4) = 1/4$, which is what a contraction near the fixed point predicts.

### Common mistake

Solving $L = g(L)$ and stopping there. The equation can have several roots (here $2$ and $-1$), and without the monotone-bounded argument nothing says the sequence converges at all — $a_{n+1} = a_n^2 + 1$ has no real fixed point and diverges.
