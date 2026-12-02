# The Matrix Exponential

**Matrix exponential:** For a square matrix $A$, $e^{At} = \sum_{n=0}^{\infty} (At)^n/n!$. The series converges for every matrix, and it is the matrix analogue of the scalar exponential.

## The series definition

The definition copies the scalar series, with the matrix product in place of multiplication. For a diagonal matrix the powers act entrywise, so the exponential is diagonal with the entries exponentiated. For a nilpotent matrix the series terminates, because some power of the matrix is zero.

## Worked: diagonal and nilpotent matrices

1. For $A = \operatorname{diag}(2,3)$, $e^A = \operatorname{diag}(e^2,e^3)$.
2. For $A = [[0,1],[0,0]]$, $A^2 = 0$, so $e^A = I + A = [[1,1],[0,1]]$.
3. In both cases $e^{At}$ solves $x' = Ax$ with $x(0) = I$.

## Solving x' = Ax

Differentiating the series term by term gives $\frac{d}{dt}e^{At} = A e^{At}$, and at $t = 0$ the exponential is the identity. So $x(t) = e^{At}x_0$ solves the initial value problem. When $A$ is diagonalizable, $e^{At} = P e^{Dt} P^{-1}$; the matrix exponential is the clean way to write the solution whether or not the eigenbasis is complete.

## Theorem (the matrix exponential solves the linear system)

For a constant $n\times n$ matrix $A$, define $e^{At}=\sum_{k\ge0}\frac{A^kt^k}{k!}$. Then $X(t)=e^{At}X_0$ solves $X'=AX$ with $X(0)=X_0$, and $e^{At}$ is the unique such fundamental matrix.

## Proof

The series converges absolutely for every $t$ because $\|A^kt^k/k!\|\le\|A\|^kt^k/k!$, so term-by-term differentiation is legitimate and gives $Ae^{At}=e^{At}A$. Hence $\frac{d}{dt}(e^{At}X_0)=Ae^{At}X_0$. Uniqueness follows because any two solutions of the same linear initial value problem differ by a solution of $Y'=AY$, $Y(0)=0$, and Gronwall's inequality forces that to vanish.

## Worked example

Let $A=\begin{pmatrix}0&1\\-1&0\end{pmatrix}$, i.e. $x'=y$, $y'=-x$.

**Step 1.** $A^2=-I$, $A^3=-A$, $A^4=I$, so the even terms give $\cos t\,I$ and the odd terms give $\sin t\,A$.

**Step 2.** $e^{At}=\begin{pmatrix}\cos t&\sin t\\-\sin t&\cos t\end{pmatrix}$.

**Step 3.** With $X_0=(1,0)^T$ we get $X=(\cos t,-\sin t)^T$.

**Answer.** $X(t)=(\cos t,-\sin t)$, a clockwise circle.

**Check.** $x'=-\sin t=y$ and $y'=-\cos t=-x$.

### Common mistake

Exponentiating entry by entry, $e^{At}\ne\begin{pmatrix}e^{0}&e^{t}\\e^{-t}&e^{0}\end{pmatrix}$. The exponential respects the algebra of $A$, not the entries separately.
