# Applications of the Mean Value Theorem

**Mean value theorem:** a differentiable function on an interval reaches its average rate of change at some instant, so a global statement about change is witnessed by a local one.

## Average and instantaneous rates

The mean value theorem compares the average rate over an interval with the instantaneous rate at some point inside it. The average rate of a trip is the total distance divided by the total time, and the theorem says the speedometer read exactly that value at some moment, assuming the position is a differentiable function of time. This is the physical content of the theorem: you cannot average faster than you ever went, and you cannot average slower, so the average itself is attained. The same comparison applies to any quantity whose rate is defined.

## Why the equality must occur

If the instantaneous rate were always above the average, the total change would exceed the average times the length, which contradicts the definition of the average. The same argument rules out its being always below. So the rate crosses the average value, and by the intermediate value property of derivatives it equals it at some point. Rolle's theorem is the case where the average is zero and the endpoint values are equal, and the general theorem follows by subtracting the secant line, which is why the two are proved together.

## Consequences for estimates

The theorem bounds how much a function can change over an interval by the largest size of its derivative times the length of the interval. That bound is the basis of every error estimate that uses a derivative: the linear approximation, the trapezoid error, and the convergence of numerical methods. It also shows that a function whose derivative is zero on an interval is constant there, because any two values would have zero average rate and hence a zero derivative somewhere between them, which is the reasoning behind all integration constants.

## Theorem (Consequences of the mean value theorem)

Let \(f\) be continuous on \([a,b]\) and differentiable on \((a,b)\). Then:
(i) if \(f'=0\) on \((a,b)\), then \(f\) is constant;
(ii) if \(f'=g'\) on \((a,b)\), then \(f-g\) is constant;
(iii) if \(f'\ge 0\) on \((a,b)\), then \(f\) is nondecreasing, and \(f'>0\) makes it strictly increasing;
(iv) for any \(x,y\in[a,b]\), \(|f(x)-f(y)|\le \sup|f'|\,|x-y|\).

## Proof

For (i) apply the mean value theorem to any \(x<y\): \(f(y)-f(x)=f'(c)(y-x)=0\). For (ii) apply (i) to \(f-g\), whose derivative vanishes. For (iii) the same identity gives \(f(y)-f(x)=f'(c)(y-x)\ge 0\), with strict inequality when \(f'>0\). For (iv) the identity gives \(|f(y)-f(x)|=|f'(c)|\,|y-x|\), and the supremum bounds \(|f'(c)|\).

## Worked example

Show that \(|\sin a-\sin b|\le|a-b|\) for all real \(a,b\). The derivative of \(\sin\) is \(\cos\), and \(|\cos c|\le 1\). The mean value theorem gives
\[
\sin a-\sin b=\cos(c)(a-b)
\]
for some \(c\), hence \(|\sin a-\sin b|\le|a-b|\).

**Answer.** The inequality holds for every pair \(a,b\), with equality only where \(|\cos c|=1\).

**Check.** At \(a=0\) and \(b=0.1\), \(\sin(0.1)=0.09983\), and the bound \(0.1\) is respected. The linear approximation \(\sin x\approx x\) is the same statement near zero.

### Common mistake

The mean value theorem needs continuity on the closed interval and differentiability on the open interval. Applying it to \(f(x)=|x|\) on \([-1,1]\) fails: \(f\) is not differentiable at \(0\), and no \(c\) satisfies \(f'(c)=0\). Another error is to conclude \(f\) is constant from \(f'=0\) at a single point.
