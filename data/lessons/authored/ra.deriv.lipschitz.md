# Lipschitz continuity

A Lipschitz function changes no faster than a fixed multiple of the distance. The multiple is a quantitative measure of regularity.

## The Lipschitz constant

The least \(L\) with \(|f(x)-f(y)| \le L|x-y|\) is the Lipschitz constant. For \(f(t) = 3t + 1\) it is 3, and for \(\sin t\) it is 1. A differentiable function with bounded derivative is Lipschitz with \(L\) equal to the supremum of \(|f'|\).

## Contraction and absolute continuity

A Lipschitz function is absolutely continuous, so it is differentiable almost everywhere and equals the integral of its derivative. When \(L < 1\) the map is a contraction, and iteration converges to a fixed point: \(f(t) = (t+2)/3\) has \(L = 1/3\), and iterating from 0 gives 0.666, 0.888, 0.962, approaching 1.

## Functions that fail

The square root on \([0,1]\) is not Lipschitz, because \((\sqrt{x} - 0)/(x - 0) = 1/\sqrt{x}\) is unbounded near 0. The function \(t^2\) on the whole line fails as well, since the ratio of the change to the distance grows with the points. On a bounded interval \(t^2\) is Lipschitz with constant \(2b\).

Lipschitz continuity bounds the difference quotient without demanding a derivative, and the bound is what makes iteration and integration work.

## Theorem (Lipschitz implies uniformly continuous)

If $|f(x) - f(y)| \le L|x - y|$ for all $x, y$ in a set $E$, then $f$ is uniformly continuous on $E$. The converse fails.

## Proof

Given $\varepsilon > 0$ take $\delta = \varepsilon/L$ when $L > 0$; then $|x - y| < \delta$ implies $|f(x) - f(y)| < \varepsilon$, with $\delta$ independent of the point. If $L = 0$ the function is constant.

## Worked example

Show $f(x) = \sqrt{x}$ is uniformly continuous on $[1,4]$ with a Lipschitz constant.

**Step 1.** For $x, y \in [1,4]$, $|\sqrt x - \sqrt y| = \frac{|x-y|}{\sqrt x + \sqrt y} \le \frac{|x-y|}{2}$.

**Step 2.** So $L = 1/2$ works on this interval.

**Step 3.** Uniform continuity follows with $\delta = 2\varepsilon$.

**Answer.** $f$ is Lipschitz with constant $1/2$ on $[1,4]$.

**Check.** At $x = 1$ and $y = 1.01$ the difference of roots is $0.004987$ against $0.01$, a ratio $0.4987$, below the bound $1/2$.

### Counterexample

Uniform continuity is strictly weaker. On $[0,1]$ the function $\sqrt x$ is uniformly continuous, being continuous on a compact set, but it is not Lipschitz: at $x = 0$ and $y = h$ the ratio $\frac{\sqrt h}{h} = h^{-1/2}$ is unbounded as $h \to 0$. No constant $L$ can control the vertical slope at the origin, and the derivative blow-up is exactly what Lipschitz rules out.
