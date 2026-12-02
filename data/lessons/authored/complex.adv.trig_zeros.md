# Zeros of complex trigonometric functions

Complex sine and cosine are defined through exponentials. Their zeros are real and evenly spaced.

## Solve a trigonometric zero

Set sine z equal to zero. The exponential form gives e to the i z equal to e to the minus i z. The solutions are integer multiples of pi.

## State the period

Sine and cosine have period 2 pi. A scaled function sine of k z has period 2 pi over k. The period controls how often the zeros repeat.

## Count zeros in a range

The zeros of sine are k pi for integer k. Count the integers k whose multiples lie in the interval. A closed interval includes both endpoints when they are zeros.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (The zeros of sine and cosine in the complex plane)

$\sin z=0$ exactly for $z=k\pi$, and $\cos z=0$ exactly for $z=\tfrac{\pi}{2}+k\pi$, with $k\in\mathbb{Z}$. In particular both functions have only real zeros, each simple, and neither is bounded on $\mathbb{C}$.

## Proof

From $e^{2iz}-1=2i\sin z$, the equation $\sin z=0$ is equivalent to $e^{2iz}=1$, that is $2iz=2\pi i k$ for some integer $k$, so $z=k\pi$. Differentiating, $(\sin z)'=\cos z$ and $\cos(k\pi)=(-1)^k\neq0$, so each zero is simple. Similarly $\cos z=0$ is $e^{2iz}=-1$, that is $2iz=(2k+1)\pi i$, giving $z=\pi/2+k\pi$, with $(\cos z)'=-\sin(\pi/2+k\pi)=\mp1\neq0$. For unboundedness, $|\sin(iy)|^2=\sinh^2y\to\infty$ as $|y|\to\infty$. Any bounded entire function would be constant by Liouville, and $\sin$ is not constant.

## Worked example

Solve $\sin z=2$, which has no real solution.

**Step 1.** From $\sin z=(e^{iz}-e^{-iz})/(2i)$ the equation is $e^{iz}-e^{-iz}=4i$. Put $u=e^{iz}$: $u^2-4iu-1=0$.

**Step 2.** Solve the quadratic: $u=\dfrac{4i\pm\sqrt{-16+4}}{2}=2i\pm i\sqrt3=i\,(2\pm\sqrt3)$.

**Step 3.** Both roots are pure imaginary and positive-imaginary, so $\ln u=\ln(2\pm\sqrt3)+i\pi/2+2\pi i k$, giving
$$iz=\ln(2\pm\sqrt3)+i\tfrac{\pi}{2}+2\pi i k .$$

**Step 4.** Divide by $i$: $z=\tfrac{\pi}{2}+2\pi k-i\ln(2\pm\sqrt3)$. Since $\ln(2-\sqrt3)=-\ln(2+\sqrt3)$, the two signs are opposite imaginary parts.

**Answer.** $z=\tfrac{\pi}{2}+2\pi k\pm i\ln(2+\sqrt3)$, with $\ln(2+\sqrt3)=1.31696$.

**Check.** At $x=\pi/2$, $\sin x=1$ and $\cos x=0$, so $\sin z=\cosh(\ln(2+\sqrt3))+0i=\tfrac12\left((2+\sqrt3)+\tfrac{1}{2+\sqrt3}\right)=\tfrac12(3.73205+0.26795)=2$ exactly.

### Common mistake

Claiming $\sin z=\tfrac12$ has non-real solutions. The quadratic here has $|u|=1$ for every root when $|c|\le1$, so $|\sin z|\le1$ forces $y=0$: real targets inside $[-1,1]$ are met only on the real axis, and non-real solutions appear only for $|c|>1$.
