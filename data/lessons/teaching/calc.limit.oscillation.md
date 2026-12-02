# Oscillation

**Oscillation:** the spread between the supremum and the infimum of a function on a set; a function is continuous at a point exactly when its oscillation on shrinking neighbourhoods tends to zero.

## Measuring spread on a set

The oscillation of a function on a set is the supremum of the function there minus its infimum there, so it measures how far apart the values get rather than how large they are. A constant function has oscillation zero on every set. A function that climbs from below zero to above one has oscillation at least one. This is a single number attached to a set, and it turns the question of continuity, which is about values being close at nearby points, into a question about a number that shrinks.

## Continuity through oscillation

A function is continuous at a point exactly when its oscillation on the intervals shrinking to that point tends to zero. Continuity says the values near the point stay close to the value at the point, and the oscillation of such a neighbourhood is bounded by twice the allowed error, so it can be made as small as wanted. Conversely, if the oscillation tends to zero then the values are forced close to the value at the point. Discontinuity is therefore a positive oscillation that survives every shrinking, which makes the notion quantitative rather than merely negative.

## The oscillating example

The function that takes the sine of one over its input, with any value at zero, has oscillation two on every interval containing zero, because the sine visits values arbitrarily close to both one and minus one near zero however small the interval. So the oscillation does not tend to zero and the function is discontinuous there, whatever value is assigned at the point. This is the standard witness that a function can be bounded and yet fail continuity, and the oscillation is the number that says so. Monotone functions behave oppositely: their oscillation on a small interval is exactly the jump across it.

## Theorem (Oscillation and the existence of a limit)

For a function \(f\) and a set \(I\), the oscillation is
\[
\omega(f,I)=\sup_{x\in I} f(x) - \inf_{x\in I} f(x).
\]
For a point \(a\), let \(\omega(f,a)=\lim_{\delta\to 0^+}\omega\bigl(f,(a-\delta,a+\delta)\setminus\{a\}\bigr)\). Then \(\lim_{x\to a}f(x)\) exists and is finite exactly when \(\omega(f,a)=0\).

## Proof

If the limit is \(L\), then for every \(\varepsilon>0\) all values of \(f\) near \(a\) lie in \((L-\varepsilon,L+\varepsilon)\), so the oscillation over a sufficiently small punctured interval is at most \(2\varepsilon\); letting \(\varepsilon\to 0\) gives \(\omega(f,a)=0\). Conversely, if the oscillation tends to zero, choose for each \(n\) a radius \(\delta_n\) with oscillation below \(1/n\) and a point \(x_n\) in that punctured interval. The values \(f(x_n)\) form a Cauchy sequence, because any two of them differ by at most \(1/n\) once both radii are at most \(\delta_n\). Its limit \(L\) is independent of the choices, and every value near \(a\) is within \(1/n\) of \(L\), so \(f\to L\).

### Common mistake

Boundedness of \(f\) near \(a\) does not imply that a limit exists. The function \(\sin(1/x)\) is bounded on \((0,1)\), but its oscillation on every interval \((0,\delta)\) is 2, so it has no limit at 0. A second error is to evaluate oscillation only at the point instead of over shrinking intervals; a single value \(f(a)\) says nothing about the surrounding values.
