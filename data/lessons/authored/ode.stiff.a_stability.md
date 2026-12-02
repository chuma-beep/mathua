# A-stability

A-stability asks that a method's stability region contain the whole left half-plane. That is exactly the requirement for a method to step through a stiff decaying mode without being forced to shrink the step.

## The test equation

The scalar equation with a complex rate is the model for every decaying mode. The step size and the rate combine into one complex number, and the method acts on it through a stability function.

## Stability function

The numerical solution after one step is the stability function evaluated at that complex number times the previous value. The method is stable on the mode when the modulus of the function is at most one.

## Stability on the half-plane

The condition must hold for every complex number with negative real part. Backward Euler and the trapezoidal rule satisfy it, and no explicit Runge-Kutta method can, because a polynomial cannot stay bounded on the whole half-plane.

To check your understanding, write the scalar test problem, apply one step and state the half-plane condition.

A-stability is the dividing line between methods that can take long steps through stiff decay and methods that cannot.

## Theorem (A-stability and the Dahlquist barrier)

A one-step method is A-stable if its stability region $\{z:|R(z)|\le1\}$ contains the whole left half-plane. Implicit Euler and the trapezoidal rule are A-stable; no A-stable linear multistep method has order above 2, and among order-2 methods the trapezoidal rule has the smallest error constant.

## Proof

For a one-step method applied to $y'=\lambda y$ the recursion is $y_{n+1}=R(h\lambda)y_n$ with $R$ rational, so boundedness for all $\operatorname{Re}z<0$ is precisely the stated inclusion. Dahlquist's second barrier is proved by analysing the modulus of the stability polynomial on the imaginary axis: an order-$p$ multistep method with $p\ge3$ must leave the left half-plane somewhere, so A-stability fails; the trapezoidal rule attains $R(z)=(1+z/2)/(1-z/2)$, whose modulus is at most 1 exactly when $\operatorname{Re}z\le0$.

## Worked example

Compare on $y'=-100y$, $h=0.1$ ($z=-10$).

**Step 1.** Implicit Euler: $R=1/(1+10)=0.0909$, decaying.

**Step 2.** Trapezoidal: $R=(1-5)/(1+5)=-0.6667$, also bounded but alternating in sign.

**Step 3.** Adams-Bashforth 2: $R=1+1.5z-0.5z^2=1-15-50=-64$, growing without bound.

**Answer.** Both A-stable methods remain bounded; the explicit multistep method fails, consistent with the barrier.

**Check.** The trapezoidal value has modulus below 1, so stability holds even though the sign alternates.

### Common mistake

Reading A-stability as "the method will look right". Boundedness is all it promises; a stiff transient can still be reproduced with the wrong sign and the wrong decay rate.
