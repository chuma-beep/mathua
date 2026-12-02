# Trigonometric functions from exponentials

Euler's formula \(e^{i\theta} = \cos\theta + i\sin\theta\) gives the exponential form of a complex number. Adding and subtracting the formula at \(\theta\) and at \(-\theta\) isolates the cosine and the sine.

## Cosine as an average

Adding the two formulas: \(e^{i\theta} + e^{-i\theta} = 2\cos\theta\), because the sine terms cancel and the cosines add. So \(\cos\theta = \frac{e^{i\theta} + e^{-i\theta}}{2}\).

That is the identity to know: cosine is the even part of the exponential, its average under \(\theta \mapsto -\theta\).

## Sine as a difference

Subtracting: \(e^{i\theta} - e^{-i\theta} = 2i\sin\theta\), so \(\sin\theta = \frac{e^{i\theta} - e^{-i\theta}}{2i}\). The \(2i\) in the denominator is the part that is easy to lose.

Sine is the odd part of the exponential, and the extra \(i\) is what makes the result real for real \(\theta\).

## Euler's formula behind both

Both identities are Euler's formula read twice, and they are the standard route from trigonometry to exponentials: a product of sines and cosines becomes a sum of exponentials, which is why trig identities simplify so well in this form.

For complex arguments the same formulas define \(\cos z\) and \(\sin z\), and they are then unbounded, unlike their real restrictions.

## Theorem (Trigonometric functions through the exponential)

For all $z\in\mathbb{C}$,
$$\sin z=\frac{e^{iz}-e^{-iz}}{2i},\qquad \cos z=\frac{e^{iz}+e^{-iz}}{2},\qquad \sin^2 z+\cos^2 z=1,$$
and writing $z=x+iy$,
$$\sin z=\sin x\cosh y+i\cos x\sinh y,\qquad |\sin z|^2=\sin^2x+\sinh^2y .$$

## Proof

Expand both exponentials in power series:
$$e^{iz}-e^{-iz}=\sum_{n\ge0}\frac{(iz)^n-(-iz)^n}{n!}=2\sum_{n\ \mathrm{odd}}\frac{i^n z^n}{n!}.$$
For odd $n=2m+1$, $i^{2m+1}=i(-1)^m$, so the sum equals $2i\sum_m(-1)^m z^{2m+1}/(2m+1)!$, which is $2i\sin z$. The cosine identity is the same computation over even $n$. The Pythagorean relation follows by multiplying out $(\frac{e^{iz}-e^{-iz}}{2i})^2+(\frac{e^{iz}+e^{-iz}}{2})^2$, where the mixed terms cancel and the squares combine to $1$. The real-and-imaginary form uses $e^{i(x+iy)}=e^{-y}(\cos x+i\sin x)$ and $e^{-i(x+iy)}=e^{y}(\cos x-i\sin x)$, then collects real and imaginary parts and identifies $\cosh y=(e^y+e^{-y})/2$, $\sinh y=(e^y-e^{-y})/2$.

## Worked example

Evaluate $\sin(1+i)$.

**Step 1.** Identify $x=1$, $y=1$, so $\sin(1+i)=\sin1\cosh1+i\cos1\sinh1$.

**Step 2.** Insert the constants: $\sin1=0.84147$, $\cos1=0.54030$, $\cosh1=1.54308$, $\sinh1=1.17520$.

**Step 3.** Multiply: real part $0.84147\times1.54308=1.29846$, imaginary part $0.54030\times1.17520=0.63496$.

**Answer.** $\sin(1+i)\approx1.29846+0.63496i$.

**Check.** $|\sin(1+i)|^2=\sin^21+\sinh^21=0.70807+1.38110=2.08917$, so the modulus is $1.44539$, and indeed $1.29846^2+0.63496^2=1.68600+0.40317=2.08917$.

### Common mistake

Assuming $|\sin z|\le1$ persists in the complex plane. The bound comes from the real identity $|\sin x|\le1$; the complex formula $|\sin z|^2=\sin^2x+\sinh^2y$ grows like $e^{2|y|}/4$, so $\sin(1+i)$ already exceeds 1 in modulus, and by Liouville no nonconstant entire function is bounded.
