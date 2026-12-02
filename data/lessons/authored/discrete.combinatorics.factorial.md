# Factorials

## Definition

For a whole number \(n \ge 1\), the **factorial** \(n!\) is the product of every whole number from 1 to \(n\):

\[n! = 1 \times 2 \times \cdots \times n\]

So \(3! = 1 \times 2 \times 3 = 6\) and \(5! = 120\). The empty product is defined as \(0! = 1\), which is the value that makes the counting formulas below work for the empty case rather than a convention invented for its own sake.

## Counting arrangements

A factorial counts *orderings*. The number of ways to arrange \(n\) distinct objects in a row is \(n!\): pick which object goes first, \(n\) ways, then which goes second, \(n-1\) ways, and so on down to 1, and the product rule multiplies them.

Five distinct books can be shelved in \(5! = 120\) orders. Add one book and the count multiplies by 6, because the sixth book can be inserted into any of the six gaps in each existing order.

## Growth

Factorials grow faster than any fixed power or exponential of \(n\), which is why they appear as the dividing factor in every counting formula that treats some objects as identical. Comparing \(10! = 3{,}628{,}800\) with \(2^{10} = 1024\) shows the difference early; by \(20!\) the value has passed \(2.4 \times 10^{18}\).

Because the growth is so fast, count with the formula and cancel before multiplying, rather than computing a factorial and dividing afterwards.

## Theorem (orderings of a set)

A set of $n$ distinct objects has $n!$ orderings.

## Proof

Build the ordering left to right. The first position admits $n$ objects, the second $n-1$ remaining, and so on, so the product rule gives $n(n-1)\cdots1=n!$. Every ordering arises exactly once by this construction, so the count is exact.

## Worked example

How many arrangements of the letters of LEVEL are there?

**Step 1.** There are 5 letters, so $5!=120$ arrangements if all were distinct.

**Step 2.** L appears twice and E appears twice, so each arrangement is counted $2!\cdot2!=4$ times.

**Step 3.** $120/4=30$.

**Answer.** 30 distinct arrangements.

**Check.** Fixing the two L positions leaves $\binom{3}{2}=3$ ways to place the E's and 2 orders for V, giving $3\cdot2=6$ per L-placement and $5$ L-placement pairs: $5\cdot6=30$. Agrees.

### Common mistake

Using $n!$ for a multiset. Repeated letters divide the count by the factorials of the repetition numbers.
