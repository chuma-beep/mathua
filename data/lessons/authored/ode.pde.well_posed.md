# Well-posed problems

A boundary-value problem is well posed when it has exactly one solution and that solution depends continuously on its data. Hadamard separated the three requirements because a problem can fail any one of them while still looking harmless.

## The three requirements

Existence asks that a solution be available, uniqueness asks that there be only one, and continuous dependence asks that a small change of data produce a small change of solution. All three are needed before a numerical answer can be trusted.

## Failure by data

Hadamard's Cauchy problem for Laplace's equation is the standard counterexample. The boundary data can be changed by an arbitrarily small amount while the solution changes by an arbitrarily large amount, so the third requirement fails even though a solution exists.

## Why the definition matters

A discretisation inherits the conditioning of the continuous problem. An ill-posed problem needs regularisation before discretisation, because a finer mesh makes the discrete answer worse rather than better.

To check your understanding, state the three Hadamard requirements, state the data for the Cauchy problem and relate conditioning to discretisation.

Well-posedness is a property of the problem and its data, not of the method used to solve it.

## Theorem (Hadamard well-posedness)

A problem is well posed if a solution exists, is unique, and depends continuously on the data in some norm. The heat equation forward in time is well posed in $L^2$; the same equation backward in time is not.

## Proof

For the forward problem the solution operator multiplies the $n$-th Fourier mode by $e^{-kn^2t}$, whose norm is at most one, so perturbations of size $\varepsilon$ in the data produce perturbations of size at most $\varepsilon$: continuous dependence holds, and uniqueness follows because a zero datum gives the zero solution. Backward in time the multiplier is $e^{+kn^2t}$, which is unbounded; the data $\frac1n\sin(nx)$ have norm $\frac1n\to0$ while the solution at time $t$ has amplitude $\frac{e^{kn^2t}}{n}\to\infty$, so no continuous dependence is possible.

## Worked example

Take $u_t=-u_{xx}$ on $(0,\pi)$ with $u(0)=u(\pi)=0$ and data $u_0(x)=\frac1n\sin(nx)$.

**Step 1.** The solution is $u(t,x)=\frac1n e^{n^2t}\sin(nx)$.

**Step 2.** The data have $L^2$ norm $\frac{1}{n}\sqrt{\pi/2}\to0$.

**Step 3.** At fixed $t>0$ the norm is $\frac{e^{n^2t}}{n}\sqrt{\pi/2}\to\infty$.

**Answer.** The backward problem is ill posed: arbitrarily small data give arbitrarily large solutions.

**Check.** At $n=4$, $t=10^{-3}$ the amplification is $e^{0.016}/4=0.254$, already comparable to the data.

### Common mistake

Assuming a linear equation is automatically stable. Linearity gives uniqueness, not continuity of the solution map, and the sign of $t$ decides that.
