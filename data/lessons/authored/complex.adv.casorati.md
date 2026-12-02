# The Casorati-Weierstrass theorem

Near an essential singularity an analytic function comes arbitrarily close to every complex value.

## Identify an essential singularity

Look at the Laurent series at the point. An essential singularity has infinitely many negative-power terms. A pole has only finitely many.

## Describe the local image

Every neighbourhood of an essential singularity has an image dense in the complex plane. The function does not need to attain the value. It only needs to come arbitrarily close.

## Apply Casorati-Weierstrass

The theorem rules out a removable singularity or a pole when the image is not dense. It is weaker than Picard's theorem, which gives an omitted value.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Casorati-Weierstrass)

If $z_0$ is an isolated essential singularity of $f$, then for every neighbourhood $U$ of $z_0$ the image $f(U\setminus\{z_0\})$ is dense in $\mathbb{C}$: given $w\in\mathbb{C}$ and $\varepsilon>0$ there is $z\in U$ with $|f(z)-w|<\varepsilon$.

## Proof

Suppose some disc $|w-w_0|<\delta$ is missed near $z_0$, so $|f(z)-w_0|\ge\delta$ on a punctured neighbourhood. Then
$$ g(z)=\frac{1}{f(z)-w_0} $$
is analytic and bounded by $1/\delta$ there. By the removable singularity theorem $g$ extends analytically across $z_0$, with some finite value $c$ and Taylor expansion $g(z)=c+a_k(z-z_0)^k+\cdots$.

If $c\ne0$ then $f=w_0+1/g$ is analytic at $z_0$, contradicting that $z_0$ is essential. If $c=0$ then $g$ has a zero of order $k$, so $1/g$ has a pole of order $k$ at $z_0$, again contradicting essential. So no disc is missed.

## Worked example

Take $f(z)=e^{1/z}$ near $z_0=0$ and the target $w=-3$.

**Step 1.** Solve $e^{1/z}=w$: $1/z=\log w+2\pi i k=\ln3+i(\pi+2\pi k)$.

**Step 2.** Invert: $z_k=\dfrac{1}{\ln3+i(\pi+2\pi k)}$.

**Step 3.** As $|k|\to\infty$ the denominator has modulus $\sqrt{(\ln3)^2+(\pi+2\pi k)^2}\to\infty$, so $z_k\to0$.

**Answer.** Values $e^{1/z_k}=-3$ occur arbitrarily close to $0$, so $-3$ is a limit of values of $f$ near the singularity.

**Check.** $|z_k|$ is proportional to $1/|k|$, so for $|k|\ge10^4$ we already have $|z_k|<10^{-4}$; and $e^{1/z_k}=w$ exactly by construction.

### Common mistake

Density does not mean surjectivity or that every value is attained near the singularity. The function $e^{1/z}$ never takes the value $0$, since $e^{u}\ne0$ for every $u$, yet $0$ is a limit point of its values near $0$; concluding that $e^{1/z}=0$ has solutions near the origin confuses density with hitting.
