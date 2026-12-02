# Limit of a sequence

## The epsilon definition

A sequence \(a_n\) tends to \(L\) when every positive \(\epsilon\) admits an index \(N\) such that \(|a_n-L|<\epsilon\) for all \(n>N\). Take \(a_n = 1/n\) and \(L = 0\). The inequality \(1/n < \epsilon\) holds once \(n > 1/\epsilon\), so \(\epsilon = 0.01\) needs \(N = 100\) while \(\epsilon = 0.001\) needs \(N = 1000\). The index depends on the tolerance.

## Limit laws

Sums, products and quotients of convergent sequences converge to the matching combination, provided the denominator limit is not zero. If \(a_n \to 3\) and \(b_n \to 5\), then \(2a_n - b_n \to 6 - 5 = 1\), the product \(a_n b_n \to 15\) and the quotient \(a_n/b_n \to 3/5\). Each step quotes a limit already known, so no new epsilon argument is needed.

## A rational limit

Divide numerator and denominator by the highest power of \(n\) present. For \(a_n = (3n^2+2n)/(n^2-7)\) division by \(n^2\) gives \((3+2/n)/(1-7/n^2)\), which tends to 3. At \(n = 100\) the value is \(30200/9993 \approx 3.022\), just above 3 as the positive correction predicts. Degrees decide the outcome: a larger numerator diverges and a larger denominator gives zero.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Worked example

Show that \(a_n=(3n^2+2)/(n^2-n+1)\) tends to \(3\). Compute
\[
a_n-3=\frac{3n^2+2-3n^2+3n-3}{n^2-n+1}=\frac{3n-1}{n^2-n+1}.
\]
For \(n\ge2\), the numerator is below \(3n\) and the denominator is at least \(n^2/2\), so
\[
|a_n-3|\le\frac{3n}{n^2/2}=\frac6n.
\]
Given \(\varepsilon>0\), choose \(N=\lceil6/\varepsilon\rceil\). Then \(n>N\) gives \(|a_n-3|<\varepsilon\). For \(\varepsilon=0.01\) the choice is \(N=600\), and \(a_{601}=3.004997\). The bound is not the smallest possible, and it does not need to be; it only needs to tend to zero.

## Derivation

A sequence \(a_n\) tends to \(L\) when for every \(\varepsilon>0\) there is an index \(N\) such that \(|a_n-L|<\varepsilon\) for all \(n>N\). The definition is used by producing such an \(N\), usually by bounding \(|a_n-L|\) by a simpler expression that tends to zero.

The limit laws follow from the triangle inequality. If \(a_n\to A\) and \(b_n\to B\), then
\[
|(a_n+b_n)-(A+B)|\le|a_n-A|+|b_n-B|,
\]
so the sum converges to \(A+B\). For the product, add and subtract \(a_nB\):
\[
|a_nb_n-AB|\le|a_n||b_n-B|+|B||a_n-A|,
\]
and \(|a_n|\) is bounded because a convergent sequence is bounded. The quotient follows from the product and from \(1/b_n\to1/B\), which uses \(|b_n|>|B|/2\) eventually. The squeeze theorem handles comparisons: if \(b_n\le a_n\le c_n\) and \(b_n,c_n\to L\), then \(a_n\to L\). The monotone convergence theorem supplies limits without a candidate: a bounded increasing sequence converges to its supremum. These tools replace most epsilon arguments, but each rests on the definition.
