# Leontief Input-Output Models

An economy can be divided into sectors that consume one another's output. A Leontief model records those internal demands and asks how much each sector must produce to meet a final demand.

## Consumption and Technology Matrices

Let \(A\) be the technology matrix. Its entry \(a_{ij}\) is the amount of sector \(i\)'s output needed to produce one unit of sector \(j\)'s output. Each column therefore describes the inputs consumed by one sector.

For a two-sector economy the matrix has four entries: \(a_{11}\), \(a_{12}\), \(a_{21}\) and \(a_{22}\). The first column lists what sector 1 consumes, and the second column lists what sector 2 consumes.

The row sums of \(A\) measure how much of a sector's output is consumed by all sectors per unit of total production. A row sum below 1 leaves output for final demand.

## Solving (I - A)x = d

Let \(x\) be total production and \(d\) the final demand. Internal consumption is \(Ax\), so the balance equation is

\(x = Ax + d\).

Rearranging gives

\((I-A)x = d\).

When \(I-A\) is invertible, the production plan is

\(x = (I-A)^{-1}d\).

For a one-sector economy with technology coefficient \(a\), this reduces to \(x=d/(1-a)\). A sector that consumes half of its own output must produce twice the final demand.

## Productive Economies and the Inverse

The matrix \(I-A\) is invertible when its determinant is nonzero. For a two-sector model,

\(\det(I-A)=(1-a_{11})(1-a_{22})-a_{12}a_{21}\).

A positive determinant with nonnegative entries indicates that the economy can meet final demand without negative production. Such an economy is called productive.

The inverse \((I-A)^{-1}\) is the total requirements matrix. Its entries show how much extra output each sector must generate, directly and indirectly, for one additional unit of final demand. Leontief models therefore turn a system of balance equations into a practical planning tool.

## Theorem (a productive input-output economy has a unique solution)

For a nonnegative input matrix $A$ with spectral radius $\rho(A)<1$, the system $x=Ax+d$ has the unique solution $x=(I-A)^{-1}d=\sum_{k\ge0}A^kd$ for every demand $d\ge0$, and $(I-A)^{-1}\ge0$.

## Proof

If $\rho(A)<1$ then $I-A$ is invertible, because an eigenvalue 1 of $A$ would violate the spectral-radius bound, and the Neumann series converges since $\|A^k\|^{1/k}\to\rho(A)<1$. The series has nonnegative terms, so the inverse is nonnegative, and the expansion $x=d+Ad+A^2d+\cdots$ is the direct plus indirect demand. Uniqueness is the invertibility of $I-A$.

## Worked example

Take $A=\begin{pmatrix}0.2&0.3\\0.1&0.2\end{pmatrix}$ and $d=(10,5)$.

**Step 1.** $I-A=\begin{pmatrix}0.8&-0.3\\-0.1&0.8\end{pmatrix}$ with determinant $0.64-0.03=0.61$.

**Step 2.** $(I-A)^{-1}=\frac1{0.61}\begin{pmatrix}0.8&0.3\\0.1&0.8\end{pmatrix}$.

**Step 3.** $x=\frac1{0.61}(8+1.5,\ 1+4)=\frac1{0.61}(9.5,5)=(15.5738,8.1967)$.

**Answer.** $x\approx(15.574,8.197)$.

**Check.** $Ax=(0.2\cdot15.574+0.3\cdot8.197,\ 0.1\cdot15.574+0.2\cdot8.197)=(5.5738,3.1967)$ and $x-Ax=(10,5)=d$.

### Common mistake

Using $x=d+Ad$ and stopping there, which counts only the first round of indirect demand; the geometric series is the whole answer.
