# Generator and parity-check matrices

Generator and parity-check matrices belongs to discrete_math.coding. This lesson separates the idea into three question families: codeword from matrix, nullspace or parity check and rank and dimension. Each section names the object, shows the computation and states how to check the result.

## Codeword from matrix

The first family asks for codeword from matrix. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Nullspace or parity check

The second family asks for nullspace or parity check. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Rank and dimension

The third family asks for rank and dimension. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood generator and parity-check matrices, not just memorised a formula.

## Theorem (a systematic generator determines its parity check)

If $G=[I_k\mid A]$ is a systematic generator matrix of a binary code, then $H=[A^{\mathsf T}\mid I_{n-k}]$ satisfies $GH^{\mathsf T}=0$, and the code is exactly $\{x:Hx^{\mathsf T}=0\}$.

## Proof

Write $G$ in block form. Then $GH^{\mathsf T}=[I_k\mid A]\begin{pmatrix}A\\ I_{n-k}\end{pmatrix}=A+A=0$ over $\mathbb F_2$. For the reverse inclusion, a vector $x=(u\mid v)$ satisfies $Hx^{\mathsf T}=A^{\mathsf T}u^{\mathsf T}+v^{\mathsf T}=0$, so $v=uA$, which means $x=uG$. Hence the null space of $H$ is precisely the row space of $G$.

## Worked example

Take $G=\begin{pmatrix}1&0&1&1\\0&1&1&0\end{pmatrix}$, so $k=2$, $n=4$ and $A=\begin{pmatrix}1&1\\1&0\end{pmatrix}$.

**Step 1.** Transpose: $A^{\mathsf T}=\begin{pmatrix}1&1\\1&0\end{pmatrix}$ because $A$ is symmetric here.

**Step 2.** Append the identity: $H=\begin{pmatrix}1&1&1&0\\1&0&0&1\end{pmatrix}$.

**Step 3.** Check the codeword $1011$: first parity row gives $1+0+1+0=0$, second gives $1+0+0+1=0$ in $\mathbb F_2$.

**Answer.** $H$ as displayed is a parity-check matrix, and $1011$ passes both checks.

**Check.** The non-codeword $1000$ fails: the first row gives $1$ and the second gives $1$, a nonzero syndrome $(1,1)$, so it is detected.

### Common mistake

The parity-check block is $A^{\mathsf T}$, not $A$; for a non-symmetric $A$ using $A$ produces a matrix whose null space is a different code. A second mistake is forgetting that all arithmetic is mod 2, so a "sum" of two 1s is 0 rather than 2.
