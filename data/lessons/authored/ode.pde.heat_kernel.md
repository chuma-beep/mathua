# The heat kernel

The heat kernel is the response of the heat equation to a point source. Every solution on the whole line is a weighted average of its initial data against that kernel.

## The Gaussian kernel

The kernel is a normal density whose variance grows in proportion to time. It integrates to one for every positive time, so the total heat is conserved while the profile spreads.

## Convolution

The solution is the convolution of the initial data with the kernel. Each point of the initial profile contributes an independent Gaussian that widens as time advances.

## Scaling

The width grows as the square root of time and the height falls as its reciprocal. The product of height and width stays constant, which is the statement that mass is preserved.

To check your understanding, write the kernel at a given time, form the convolution integral and track the width in time.

The kernel makes the smoothing property explicit, because a convolution with a Gaussian averages the data over a neighbourhood that grows with time.

## Theorem (the Gaussian fundamental solution)

The function $G(x,t)=\frac{1}{\sqrt{4\pi kt}}e^{-x^2/(4kt)}$ for $t>0$ satisfies $G_t=kG_{xx}$ on $\mathbb R$, has $\int_{\mathbb R}G\,dx=1$, and converges to the Dirac mass at the origin as $t\downarrow0$. Hence $u(t,x)=\int G(x-y,t)u_0(y)\,dy$ solves the initial value problem.

## Proof

Differentiating gives $G_t=\bigl(\frac{x^2}{4kt^2}-\frac{1}{2t}\bigr)G$ and $G_{xx}=\bigl(\frac{x^2}{4k^2t^2}-\frac{1}{2kt}\bigr)G$, so $kG_{xx}=G_t$. The normalisation is the Gaussian integral with the substitution $z=x/\sqrt{4kt}$, and the concentration as $t\downarrow0$ follows because the mass stays 1 while the width tends to zero.

## Worked example

Take $k=1$, $t=1$ and $x=0$.

**Step 1.** $G(0,1)=\frac{1}{\sqrt{4\pi}}=0.28209$.

**Step 2.** At $x=1$: $G(1,1)=\frac{1}{\sqrt{4\pi}}e^{-1/4}=0.28209\cdot0.77880=0.21970$.

**Step 3.** The ratio $G(1,1)/G(0,1)=0.7788$ is $e^{-x^2/(4kt)}$ with $x=1$, $kt=1$.

**Answer.** $G(0,1)=0.2821$ and $G(1,1)=0.2197$.

**Check.** Numerically $\int G\,dx\approx\sum_j G(j\Delta)\Delta$ over a fine grid returns 1 to three decimals.

### Common mistake

Dropping the factor $\sqrt{k}$ inside the square root, which breaks both the scaling and the normalisation.
