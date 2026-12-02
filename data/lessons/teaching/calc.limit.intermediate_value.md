# The Intermediate Value Theorem in Practice

**Intermediate value theorem:** a continuous function on an interval takes every value between the values at the endpoints, so a sign change forces a root.

## What the theorem promises

A continuous function on a closed interval attains every value between the values at the two ends. The practical consequence is the root-existence test: if a continuous function is negative somewhere and positive somewhere, then it comes back through zero between those points, so a root exists. The theorem tells you that a root is there; it does not tell you where, and it does not apply to a function with a break in the interval. Continuity on the whole interval is the hypothesis that cannot be dropped, because a function with a jump can skip a value entirely.

## Turning the theorem into arithmetic

For the square-root equation, the function that subtracts a constant from the square of its input is continuous everywhere and is negative at zero and positive past the unknown root. The intermediate value theorem then says the root lies in the interval, and the equation itself says the root is the square root of the constant. Reading a root out this way is a single substitution once the endpoints and the target value are known, which is why the theorem is studied as a computation and not only as an existence statement.

## Bracketing and the practical use

Numerical solvers use the theorem as a licence to search. Every method that begins with a bracketing interval, where the function has opposite signs at the two ends, is relying on the theorem to guarantee that a root exists inside. Bisection then halves the interval and preserves the sign change, so the bracket always contains a root. The theorem does not guarantee uniqueness, and a function may cross several times inside one bracket, which is why a solver that needs a particular root is given a small bracket or a good first guess.

## Theorem (The intermediate value theorem)

If \(f\) is continuous on the closed interval \([a,b]\) and \(k\) lies between \(f(a)\) and \(f(b)\), then there exists \(c \in [a,b]\) with \(f(c) = k\). In particular, if \(f(a)\) and \(f(b)\) have opposite signs, then \(f\) has a zero in \((a,b)\).

## Proof

Assume \(f(a) < k < f(b)\). Let \(S = \{x \in [a,b] : f(x) \le k\}\). The set is nonempty because it contains \(a\), and it is bounded above by \(b\), so it has a supremum \(c\). Continuity at \(c\) rules out \(f(c) < k\): then \(f < k\) on some interval to the right of \(c\), contradicting that \(c\) is an upper bound. It also rules out \(f(c) > k\): then \(f > k\) on some interval to the left of \(c\), so a smaller number than \(c\) would already bound \(S\). Hence \(f(c) = k\). The case \(f(a) > k > f(b)\) applies the same argument to \(-f\).

## Worked example

Show that \(p(x) = x^{3} + x - 1\) has a root in \((0,1)\). At the endpoints,
\[
p(0) = -1 < 0, \qquad p(1) = 1 > 0 .
\]
The polynomial is continuous on \([0,1]\), so the intermediate value theorem with \(k = 0\) gives a point \(c \in (0,1)\) where \(p(c) = 0\). Evaluating at the midpoint, \(p(0.5) = 0.125 + 0.5 - 1 = -0.375\), so the root lies in \((0.5,1)\).

**Answer.** A root exists in \((0.5,1)\), and in fact \(c \approx 0.6823\).

**Check.** \(p(0.68) = -0.005568\) and \(p(0.69) = 0.018509\), so the sign change is bracketed by these two values, as the theorem promises.

### Common mistake

The theorem needs continuity on the whole interval. The function \(f(x) = 1/x\) satisfies \(f(-1) = -1\) and \(f(1) = 1\), yet it never equals \(0\) on \([-1,1]\), because it is not continuous at \(0\). The value \(k\) must also lie between the endpoint values; continuity alone does not produce values outside that range.
