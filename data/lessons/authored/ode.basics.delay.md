# Delay differential equations

A delay differential equation uses a past value of the solution. The history on the delay interval must be prescribed.

## Evaluate the history function

Before the initial time the solution is given by a history function. The delay equation reads that past value. The history is part of the data, not an initial condition at one point.

## Advance one delay step

On the first interval the delayed term is known from the history. The equation becomes an ordinary differential equation on that interval. Its endpoint supplies the history for the next interval.

## Find the characteristic roots

Substitute an exponential into the linear delay equation. The characteristic equation contains an exponential of minus lambda times the delay. It usually has infinitely many roots.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (method of steps for a delay equation)

For $x'(t)=f(t,x(t),x(t-\tau))$ with $\tau>0$ and a prescribed history on $[-\tau,0]$, a unique solution exists forward in time and is constructed interval by interval: on $[0,\tau]$ the delayed term is known, so the equation is an ordinary one; its solution then serves as the history for $[\tau,2\tau]$, and so on.

## Proof

On $[0,\tau]$, $t-\tau\in[-\tau,0]$, so $x(t-\tau)$ is a known continuous function and the equation is a non-autonomous ODE with continuous right side; Picard–Lindelöf gives a unique solution on the interval. Inductively, having solved on $[(k-1)\tau,k\tau]$, the delayed term on $[k\tau,(k+1)\tau]$ is that known solution, and the same argument extends the solution by one step. Continuity at the joins follows because both branches agree at $k\tau$.

## Worked example

Solve $x'(t)=-x(t-1)$ with $x(t)=1$ on $[-1,0]$.

**Step 1.** For $t\in[0,1]$, $x(t-1)=1$, so $x'=-1$ and $x=1-t+C$; $x(0)=1$ gives $C=0$.

**Step 2.** So $x=1-t$ on $[0,1]$, decreasing from 1 to 0.

**Step 3.** For $t\in[1,2]$, $x(t-1)=1-(t-1)=2-t$, so $x'=t-2$ and $x=\tfrac12t^2-2t+D$ with $x(1)=0$ giving $D=\tfrac32$.

**Answer.** $x=1-t$ on $[0,1]$ and $x=\tfrac12t^2-2t+\tfrac32$ on $[1,2]$.

**Check.** At $t=1$ both pieces give 0, and $x'(1^-)=-1$ while $x'(1^+)=1-2=-1$: the derivative is continuous, as the equation requires.

### Common mistake

Solving on the whole line at once, or forgetting that the solution needs a full history interval, not just an initial value.
