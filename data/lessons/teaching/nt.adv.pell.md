# Pell's Equation

**Pell's equation:** For a positive nonsquare integer $d$, the equation $x^2 - d y^2 = 1$ has infinitely many positive integer solutions, generated from the smallest one. The smallest solution is the fundamental solution, and it can be found from the continued fraction of $\sqrt d$.

## The smallest nontrivial solution

The trivial solution $(1,0)$ always exists, so "smallest" means smallest $x$ with $y > 0$. For small $d$ it can be found by trying $x = 2, 3, \dots$ and checking whether $(x^2-1)/d$ is a perfect square.

## Worked: d = 2 and d = 5

1. For $d = 2$, $x = 3$ gives $9 - 2\cdot4 = 1$, so the fundamental solution is $(3,2)$.
2. For $d = 5$, $x = 9$ gives $81 - 5\cdot16 = 1$, so the fundamental solution is $(9,4)$.
3. For $d = 3$, $x = 2$ already works: $4 - 3\cdot1 = 1$.

## Continued fractions generate the solution

The continued fraction of $\sqrt d$ is periodic, and the fundamental solution comes from a convergent just before the period repeats. Multiplying a solution by itself in the ring $\mathbb{Z}[\sqrt d]$ produces the next one, so all solutions form a sequence. Pell's equation is the classical example of a Diophantine equation with infinitely many solutions produced by a unit group.

## Theorem (Pell solutions come from convergents)

For a nonsquare positive integer $D$, every positive solution of $x^2-Dy^2=1$ is $x=p_k$, $y=q_k$ for some convergent of $\sqrt D$, and the smallest solution generates all others.

## Proof

Suppose $x^2-Dy^2=1$ with $y\ge1$. Then
$$\left|\sqrt D-\frac{x}{y}\right|=\frac{|D y^2-x^2|}{y^2(\sqrt D+x/y)}=\frac{1}{y^2(\sqrt D+x/y)}<\frac{1}{y^2},$$
because $\sqrt D+x/y>1$. A classical consequence of the continued-fraction expansion is that every rational $x/y$ with $|\sqrt D-x/y|<1/(2y^2)$ is a convergent; the sharper bound here is obtained from $x/y>\sqrt D-1$ and gives the same conclusion by the standard lemma on best approximations.

The smallest solution $(x_1,y_1)$ generates the rest because $x_n+y_n\sqrt D=(x_1+y_1\sqrt D)^n$ satisfies the norm equation, norms multiply, and any solution larger than $(x_1,y_1)$ has a smaller one obtainable by dividing by $x_1+y_1\sqrt D$.

## Worked example

Solve $x^2-2y^2=1$.

**Step 1.** $\sqrt2=[1;2,2,\dots]$, so test convergents $3/2$, $7/5$, $17/12$, $99/70$.

**Step 2.** $3^2-2\cdot2^2=9-8=1$. This is the fundamental solution.

**Step 3.** Square it: $(3+2\sqrt2)^2=17+12\sqrt2$, and $17^2-2\cdot12^2=289-288=1$.

**Step 4.** Cube it: $(3+2\sqrt2)^3=99+70\sqrt2$, and $99^2-2\cdot70^2=9801-9800=1$.

**Answer.** The solutions begin $(3,2)$, $(17,12)$, $(99,70)$.

**Check.** $99^2=9801$ and $2\cdot70^2=2\cdot4900=9800$, differing by exactly 1.

### Common mistake

Taking a convergent that solves $x^2-Dy^2=-1$ as a solution of the plus equation, or assuming the first convergent always works: for $D=3$ the values $1,2,5,7,\dots$ alternate sign.
