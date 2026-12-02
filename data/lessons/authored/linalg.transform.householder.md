# Householder reflections

A Householder reflection mirrors a vector across the hyperplane perpendicular to a chosen direction. It is orthogonal, symmetric and has determinant minus 1.

## Reflection formula

The Householder matrix is the identity minus 2 v v transpose divided by v transpose v. Applying it to x reflects x across the hyperplane perpendicular to v. The formula preserves lengths and angles.

## Determinant

A Householder reflection is an orthogonal reflection in a hyperplane. It reverses orientation, so its determinant is minus 1. The result is independent of the chosen vector v.

## Symmetry

The matrix is symmetric because v v transpose is symmetric. It is also its own inverse, so applying the reflection twice returns the original vector. Symmetry is the quickest check on a proposed Householder matrix.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Householder reflections)

For nonzero $x\in\mathbb R^n$ let $v=x-\|x\|e_1$ and $H=I-2vv^{\mathsf T}/(v^{\mathsf T}v)$. Then $H$ is symmetric and orthogonal, $H^2=I$, and $Hx=\|x\|e_1$.

## Proof

Symmetry is clear, and $H^{\mathsf T}H=H^2=I-4vv^{\mathsf T}/v^{\mathsf T}v+4v(v^{\mathsf T}v)v^{\mathsf T}/(v^{\mathsf T}v)^2=I$. For the action, note $v^{\mathsf T}x=\|x\|^2-\|x\|x_1$ and $v^{\mathsf T}v=2\|x\|(\|x\|-x_1)$, so $2v^{\mathsf T}x/v^{\mathsf T}v=1$ and $Hx=x-v=\|x\|e_1$. Geometrically $H$ reflects across the hyperplane perpendicular to $v$.

## Worked example

Reflect $x=(3,4)$ onto the first axis.

**Step 1.** $\|x\|=5$, so $v=(3,4)-(5,0)=(-2,4)$ and $v^{\mathsf T}v=20$.

**Step 2.** $H=I-\tfrac{2}{20}\begin{pmatrix}4&-8\\-8&16\end{pmatrix}=\begin{pmatrix}0.6&0.8\\0.8&-0.6\end{pmatrix}$.

**Step 3.** $H(3,4)^{\mathsf T}=(1.8+3.2,\,2.4-2.4)^{\mathsf T}=(5,0)^{\mathsf T}$.

**Answer.** $H=\begin{pmatrix}0.6&0.8\\0.8&-0.6\end{pmatrix}$.

**Check.** $H^2=\begin{pmatrix}1&0\\0&1\end{pmatrix}$ and $\det H=-0.36-0.64=-1$, as a reflection must.

### Common mistake

Forgetting the factor $2$ or using $v=x+\|x\|e_1$ without adjusting the sign for numerical stability; the two choices differ by a sign and the safer one avoids cancellation when $x_1>0$.
