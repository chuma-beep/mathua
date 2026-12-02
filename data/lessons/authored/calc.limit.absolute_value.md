# Limits with absolute values

An absolute value changes formula at its zero. A limit there must be checked from both sides.

## Left and right formulas

For \(x<a\), \(|x-a|=-(x-a)\). For \(x>a\), \(|x-a|=x-a\). The quotient therefore has different constant values on the two sides.

Each one-sided limit is easy once the absolute value is removed.

The point \(x=a\) itself is not in the domain of the quotient, so the function value cannot settle the limit.

## When the two-sided limit fails

If the left and right limits differ, the two-sided limit does not exist. A jump discontinuity is the typical picture.

The function value at the point, if defined, does not repair a mismatch between the one-sided limits.

A graph of the quotient shows two horizontal rays with a gap at the vertical line \(x=a\).

## Sign and direction

The quotient \(|x-a|/(x-a)\) is -1 on the left and 1 on the right. The sign records the direction of approach.

Reversing the order in the denominator would reverse both signs, so keep the denominator consistent with the definition.

The quotient is a compact way to ask which side of \(a\) a point lies on.

## Theorem (Limits of absolute values)

If \(\lim_{x\to c} f(x)=L\), then \(\lim_{x\to c}|f(x)|=|L|\). The converse fails: \(|f|\) can converge while \(f\) oscillates in sign. Moreover \(\lim_{x\to c} f(x)=L\) is equivalent to \(\lim_{x\to c}|f(x)-L|=0\).

## Proof

The forward implication follows from the reverse triangle inequality,
\[
\bigl||f(x)|-|L|\bigr|\le|f(x)-L|,
\]
so an \(\varepsilon\)-neighbourhood for \(f\) gives one for \(|f|\). The equivalence holds because \(|f(x)-L|\) is exactly the distance from \(f(x)\) to \(L\).

## Worked example

Investigate \(\lim_{x\to 0}|x|/x\). For \(x>0\) the quotient is \(1\), and for \(x<0\) it is \(-1\), so the two-sided limit does not exist. Its absolute value is identically \(1\), so \(\lim_{x\to0}\bigl||x|/x\bigr|=1\).

**Answer.** The limit of the quotient does not exist; the limit of its absolute value is \(1\).

**Check.** The one-sided limits are \(1\) and \(-1\), which differ. The absolute value erases that difference.

### Common mistake

A limit for \(|f|\) does not imply a limit for \(f\). A common error is to compute the limit of \(|f|\) and then drop the bars. The correct conclusion is only \(|f(x)|\to|L|\); the sign of \(f\) may still oscillate or jump.
