# Piecewise function graphs

A piecewise function is several rules sharing one domain. Each rule owns an interval, and the graph is the pieces placed side by side. Reading the graph means first deciding which rule applies, then evaluating that rule.

## One rule at a time

The input decides the branch. Check the input against each condition before doing any arithmetic. If \(x<2\), use the rule written for \(x<2\); if \(x\ge 2\), use the other rule. The condition is about the input, not about the output or the shape of the graph.

A common mistake is to evaluate the more familiar formula. The familiar formula has no priority. The inequality is the instruction, and it must be checked every time.

## Reading the boundary

At the boundary the two pieces may meet, or they may leave a gap. A solid dot marks the value that belongs to the function; an open dot marks a value that is approached but not taken. The definition usually gives the boundary to the rule with \(\le\) or \(\ge\).

Continuity at the boundary requires both one-sided pieces to arrive at the same height. If they arrive at different heights, the graph jumps. The function is still defined, but it is not continuous there.

## The graph tells the story

A piecewise graph can model a parking fee that changes after the first hour, a tax bracket, or a shipping rate that drops above a weight. The break is part of the model, not an error in the drawing.

To evaluate, find the input on the horizontal axis, move vertically to the piece that owns that input, and read the height. To work backward, find the height and collect every input whose piece reaches it. A piecewise function can therefore have several inputs with the same output.

## Theorem (piecewise graphs are drawn branch by branch)

To graph a piecewise function, draw each branch only on the interval where its condition holds, using a filled dot where the endpoint is included and an open dot where it is excluded.

## Proof

Each branch is an ordinary function restricted to a subset of the domain, so its graph is the part of that function's graph lying over the specified interval. The endpoint convention follows from the strict or non-strict inequality in the condition, and a filled dot must lie on the branch that actually attains the value.

## Worked example

**Step 1.** $f(x)=x+1$ for $x<1$ and $x^2$ for $x\ge1$.
**Step 2.** Left branch ends at the open point $(1,2)$.
**Step 3.** Right branch starts at the filled point $(1,1)$.

**Answer.** a jump at $x=1$: the left limit is 2, the value is 1, the right limit is 1.

**Check.** Only the right branch attains $x=1$, and $f(1)=1$; the left limit 2 is not attained.

### Common mistake

drawing both branches through the join, which hides the jump or invents a value.
