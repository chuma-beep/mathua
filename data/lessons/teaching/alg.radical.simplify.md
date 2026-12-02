# Simplifying Radical Expressions

**Simplified radical:** a square root split into a whole-number factor and a square root of the largest possible squarefree number.

## Pulling out perfect squares

A radical is simplified by factoring out the largest perfect square inside it, because the square root of a product is the product of the square roots. The whole-number part that comes out is the square root of that perfect square, and what remains under the radical is squarefree, so no further square can be removed. The result is unique once the whole-number factor is as large as possible.

## An example by hand

For a number that is a perfect square times a small squarefree factor, the simplification is immediate: write the number as the square times the squarefree part, then take the square root of the square. For instance a number that is sixteen times two becomes four times the square root of two. Repeating the process with larger squares keeps the whole-number factor growing until only a squarefree part remains.

## Radicals in algebra

The same rule applies to algebraic radicals, where a perfect square may include variables raised to even powers. A variable raised to an even power leaves the radical entirely, with half the exponent, while an odd power leaves one copy behind. Restricting variables to nonnegative values avoids the ambiguity of the sign, which is why simplifying a radical expression is cleaner than inverting a square.

## Theorem (the product rule for radicals)

For $a,b\ge0$ and integer $n\ge1$, $\sqrt[n]{ab}=\sqrt[n]{a}\,\sqrt[n]{b}$. A radical is in simplest form when the radicand has no factor that is a perfect $n$-th power.

## Proof

Both sides are nonnegative and their $n$-th powers are both $ab$, so they are equal by uniqueness of the nonnegative $n$-th root. To simplify, factor the radicand as $k^n\cdot s$ with $s$ free of $n$-th power factors, giving $\sqrt[n]{k^ns}=k\sqrt[n]{s}$.

## Worked example

Simplify $\sqrt{72}$.

**Step 1.** Factor: $72=36\cdot2=6^2\cdot2$.

**Step 2.** Apply the rule: $\sqrt{72}=\sqrt{36}\sqrt2=6\sqrt2$.

**Step 3.** Check numerically: $6\sqrt2=8.4853$ and $\sqrt{72}=8.4853$.

**Answer.** $6\sqrt2$.

**Check.** Squaring gives $36\cdot2=72$.

### Common mistake

Pulling out a factor that is not a perfect square, such as writing $\sqrt{72}=2\sqrt{18}$; that is true but not simplest, since $18$ still contains $9$.
