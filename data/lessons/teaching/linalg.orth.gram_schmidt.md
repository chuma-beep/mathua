# The Gram-Schmidt Process

Gram-Schmidt turns a basis into an orthogonal basis without changing the subspace it spans. Each new vector has its projection onto the earlier directions removed, so what remains is perpendicular to all of them.

## Orthogonalising Two Vectors

Start with independent vectors $v_1$ and $v_2$. Keep $u_1 = v_1$. The projection of $v_2$ onto $u_1$ is

$$\operatorname{proj}_{u_1}(v_2) = \frac{v_2 \cdot u_1}{u_1 \cdot u_1} u_1.$$

Subtract it to get $u_2 = v_2 - \operatorname{proj}_{u_1}(v_2)$. Then $u_2 \cdot u_1 = 0$, and $u_1, u_2$ span the same plane as $v_1, v_2$.

## The Gram-Schmidt Formula

For a list $v_1, \ldots, v_k$, set $u_1 = v_1$ and for each later index

$$u_j = v_j - \sum_{i=1}^{j-1} \frac{v_j \cdot u_i}{u_i \cdot u_i} u_i.$$

Each denominator is nonzero because the earlier vectors are independent. The resulting list is orthogonal and has the same span at every stage.

## From Orthogonal to Orthonormal Bases

Divide each $u_j$ by its norm to obtain $q_j = u_j / \|u_j\|$. The vectors $q_j$ are unit length and mutually perpendicular, so they form an orthonormal basis. Collecting them as columns gives a matrix $Q$ with $Q^T Q = I$, which is the first factor in a QR decomposition.

## Theorem (Gram–Schmidt)

Given linearly independent $v_1,\dots,v_k$, define $q_1=v_1/\|v_1\|$ and recursively
$$u_j=v_j-\sum_{i<j}\langle v_j,q_i\rangle q_i,\qquad q_j=u_j/\|u_j\|.$$
Then $q_1,\dots,q_k$ are orthonormal and span the same subspace.

## Proof

Induction: at stage $j$, $u_j\neq0$ because otherwise $v_j$ would lie in the span of $q_1,\dots,q_{j-1}$, hence of $v_1,\dots,v_{j-1}$, contradicting independence. Each $u_j$ is orthogonal to the earlier $q_i$ by construction, and normalising gives unit length. Since $q_j$ is a combination of $v_j$ and earlier vectors, the spans agree at every stage.

## Worked example

Orthonormalise $v_1=(1,1,0)$, $v_2=(1,0,1)$.

**Step 1.** $\|v_1\|=\sqrt2$, so $q_1=(1,1,0)/\sqrt2$.

**Step 2.** $\langle v_2,q_1\rangle=1/\sqrt2$, so $u_2=(1,0,1)-\tfrac12(1,1,0)=(\tfrac12,-\tfrac12,1)$.

**Step 3.** $\|u_2\|=\sqrt{\tfrac14+\tfrac14+1}=\sqrt{1.5}=1.2247$, so $q_2=(1,-1,2)/\sqrt6$.

**Answer.** $q_1=(1,1,0)/\sqrt2$, $q_2=(1,-1,2)/\sqrt6$.

**Check.** $\langle q_1,q_2\rangle=(1-1+0)/\sqrt{12}=0$ and both have norm one.

### Common mistake

Subtracting projections onto the original $v_i$ instead of the already-produced $q_i$; the result then fails to be orthogonal. The classical formula is also numerically less stable than the modified version, which subtracts immediately.
