# The wave equation in one dimension

The wave equation describes a vibrating string whose solutions travel without changing shape.

## The travelling wave form

With unit speed the equation is \(u_{tt}=u_{xx}\), whose general solution is \(f(x-t)+g(x+t)\).

One profile moves right and the other left, both at speed 1. Each solves the equation on its own.

Take \(f(x)=x^{2}\). Then \(f(x-t)=(x-t)^{2}\) has second time derivative 2 and second space derivative 2, so it solves the equation.

## D'Alembert's formula

The solution with initial position \(p\) and velocity \(v\) is \(\frac{p(x-t)+p(x+t)}{2}+\frac{1}{2}\int_{x-t}^{x+t}v(s)\,ds\).

The first part splits the initial shape into two halves. The second integrates the velocity. With zero velocity and \(p(x)=\sin x\) the formula gives \(\sin x\cos t\).

At \(x=\pi/6\) and \(t=\pi/3\) the factors are 0.5 and 0.5, so \(u=0.25\).

## A worked initial profile

A string released from rest keeps its shape and oscillates in place, since the two halves travel and then recombine.

For the sine profile the value at time zero is \(\sin x\), as required. The peak falls from 1 to 0.5 at \(t=\pi/3\).

A plucked string behaves differently, because its corner splits into two travelling corners.

The two descriptions agree everywhere. The choice between them is one of convenience.

## Theorem (d'Alembert's formula)

For $u_{tt}=c^2u_{xx}$ on $\mathbb{R}$ with $u(x,0)=f(x)$ and $u_t(x,0)=g(x)$,

$$u(x,t)=\frac{f(x-ct)+f(x+ct)}{2}+\frac{1}{2c}\int_{x-ct}^{x+ct}g(s)\,ds .$$

## Proof

Factor the operator: $\partial_t^2-c^2\partial_x^2=(\partial_t-c\partial_x)(\partial_t+c\partial_x)$. In characteristic coordinates $\xi=x-ct$, $\eta=x+ct$ the equation becomes $u_{\xi\eta}=0$, whose general solution is $u=P(\xi)+Q(\eta)$. Imposing the two initial conditions gives $P'+Q'=f'/2+g/(2c)$ type relations; integrating yields the stated formula.

## Worked example

Solve $u_{tt}=u_{xx}$ with $u(x,0)=\sin x$ and $u_t(x,0)=0$.

**Step 1.** Here $c=1$, $f=\sin$, $g=0$, so the integral term vanishes.

**Step 2.** $u(x,t)=\tfrac12\left[\sin(x-t)+\sin(x+t)\right]$.

**Step 3.** Use $\sin A+\sin B=2\sin\frac{A+B}{2}\cos\frac{A-B}{2}$ to get $u=\sin x\cos t$.

**Answer.** $u(x,t)=\sin x\cos t$.

**Check.** $u_{tt}=-\sin x\cos t$ and $u_{xx}=-\sin x\cos t$, so the equation holds; $u(x,0)=\sin x$ and $u_t(x,0)=0$ hold as required.

### Common mistake

Reading the formula as "the initial shape translates". Two copies travel in opposite directions and their sum is what you see; a pulse that starts at one place splits into two halves moving apart, neither being the original pulse.
