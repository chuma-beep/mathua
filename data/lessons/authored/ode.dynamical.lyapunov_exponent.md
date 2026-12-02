# Lyapunov exponents

A Lyapunov exponent measures the exponential rate at which nearby trajectories separate. The largest exponent decides whether a trajectory is stable, neutral, or chaotic.

## Definition

The exponent is the limit of the logarithm of the separation divided by time. A positive value means the separation grows exponentially, a zero value means it grows subexponentially, and a negative value means it shrinks.

## The largest exponent

For most initial conditions the separation aligns with the direction of fastest growth, so a single number summarises the local instability. A positive largest exponent is the standard numerical signature of chaos.

## The spectrum

An n-dimensional system has n exponents, obtained from the growth rates of a basis of perturbations. Their sum is the average divergence of the field, which measures how fast volumes expand or contract.

To check your understanding, write the separation ratio, compare growth rates and count the exponents.

The exponent converts a qualitative question about sensitivity into a number that can be estimated from a single long trajectory.

## Theorem (exponential separation and the Lyapunov exponent)

For a $C^1$ flow, the limit $\lambda(x,v)=\lim_{t\to\infty}\frac1t\log\|D\Phi_t(x)v\|$, when it exists, measures the exponential rate at which nearby trajectories separate along $v$; along a periodic orbit it equals the real part of the Floquet exponent.

## Proof

The variational equation $w'=DF(x(t))w$ governs the separation. Gronwall's inequality bounds $\|w(t)\|$ between exponentials with constants built from bounds on $\|DF\|$, and the limit is the growth rate of the fundamental matrix; for a periodic orbit the monodromy matrix's eigenvalues are the Floquet multipliers, whose logarithms are the exponents.

## Worked example

The logistic map $x\mapsto4x(1-x)$ at $x_0=1/3$ has the closed form $x_n=\sin^2(2^n\theta)$ with $\theta=\arcsin(1/\sqrt3)$.

**Step 1.** $f'(x)=4-8x$, and along the orbit the product $\prod|f'(x_k)|$ grows like $2^n$.

**Step 2.** Hence $\lambda=\log2\approx0.6931$.

**Answer.** $\lambda=\log 2>0$: sensitive dependence.

**Check.** Two nearby starts differing by $10^{-6}$ separate to order 1 after about $20$ iterations, consistent with $e^{0.6931\cdot20}=2^{20}$.

### Common mistake

Reading a positive exponent as chaos for every initial condition. At the fixed point $x=1/4$ the exponent is $\log|f'(1/4)|=\log2$ as well, but the orbit is periodic; exponents are orbit-dependent.
