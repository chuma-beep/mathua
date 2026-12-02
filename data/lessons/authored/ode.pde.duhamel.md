# Duhamel's principle

Duhamel's principle builds the response to a time-dependent forcing from the response to an impulse.

## Identify the impulse response

Solve the homogeneous problem with a unit impulse at time zero. The response is the fundamental solution. It is the building block for every later forcing.

## Write the convolution

The response to a forcing f is the convolution of f with the impulse response. The convolution integrates the impulse responses started at every earlier time. This is the continuous superposition of impulses.

## Evaluate the response

Substitute the forcing into the convolution integral. The integral can be evaluated directly or with a Laplace transform. The initial condition is added separately if it is nonzero.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Duhamel's principle)

For $u_t=Au+f(t)$, $u(0)=u_0$ with $A$ generating a solution semigroup $S(t)$, the solution is
$$u(t)=S(t)u_0+\int_0^t S(t-s)f(s)\,ds .$$
For the heat equation on an eigenbasis the semigroup multiplies the $n$-th mode by $e^{-kn^2t}$.

## Proof

Differentiate the integral form: by Leibniz's rule, $u'(t)=Au(t)+\int_0^t A S(t-s)f(s)ds+f(t)$; since $S$ commutes with $A$ this is $A u(t)+f(t)$, and $u(0)=u_0$. Uniqueness follows from the maximum principle or from the energy estimate, so the formula gives the solution.

## Worked example

Solve $u_t=u_{xx}+\sin x$ on $(0,\pi)$ with zero boundary values and $u(0)=0$.

**Step 1.** The forcing is the first eigenfunction, so the response stays in that mode: $u(t,x)=a(t)\sin x$.

**Step 2.** Then $a'=-a+1$ with $a(0)=0$, giving $a=1-e^{-t}$.

**Step 3.** Hence $u=(1-e^{-t})\sin x$.

**Answer.** $u(t,x)=(1-e^{-t})\sin x$, tending to the steady state $\sin x$.

**Check.** $u_t=e^{-t}\sin x$ and $u_{xx}=-(1-e^{-t})\sin x$; the sum is $\sin x$, and $u(0)=0$.

### Common mistake

Convolving with $S(t)$ instead of $S(t-s)$. The forcing applied at time $s$ only evolves for the remaining $t-s$.
