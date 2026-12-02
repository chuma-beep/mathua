# Trace identities

The trace is the sum of the diagonal entries. It is linear and invariant under cyclic permutations of a product.

## Trace of a product

The trace of A B equals the sum over i and j of A sub i j times B sub j i. This is the sum of the diagonal entries of the product. It also equals the trace of B A.

## Trace of a square

The trace of A squared is the sum of the diagonal entries of A times A. It is not the square of the trace in general. The difference measures the failure of the entries to commute.

## Linearity

The trace of a sum is the sum of the traces. The trace of a scalar multiple is the scalar times the trace. These two rules make the trace a linear functional on matrices.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (trace identities)

$\mathrm{tr}(AB)=\mathrm{tr}(BA)$ for any compatible pair, so the trace is invariant under cyclic permutations and under similarity; also $\mathrm{tr}(A^{\mathsf T})=\mathrm{tr}(A)$ and $\mathrm{tr}(A+B)=\mathrm{tr}A+\mathrm{tr}B$.

## Proof

$\mathrm{tr}(AB)=\sum_i\sum_k a_{ik}b_{ki}=\sum_k\sum_i b_{ki}a_{ik}=\mathrm{tr}(BA)$: the double sum is the same finite sum in a different order. Cyclicity follows by iterating, $\mathrm{tr}(A^{\mathsf T})$ swaps the indices in the same sum, and additivity is termwise.

## Worked example

Let $A=\begin{pmatrix}1&2\\3&4\end{pmatrix}$, $B=\begin{pmatrix}5&6\\7&8\end{pmatrix}$.

**Step 1.** $AB=\begin{pmatrix}19&22\\43&50\end{pmatrix}$, trace $69$.

**Step 2.** $BA=\begin{pmatrix}23&34\\31&46\end{pmatrix}$, trace $69$.

**Step 3.** So $\mathrm{tr}(AB)=\mathrm{tr}(BA)=69$ even though $AB\neq BA$.

**Answer.** The traces agree.

**Check.** $\mathrm{tr}A=5$, $\mathrm{tr}B=13$, and $\mathrm{tr}(A+B)=18=5+13$.

### Common mistake

Concluding $AB=BA$ from equal traces, or assuming $\mathrm{tr}(ABC)=\mathrm{tr}(ACB)$ for every order; only cyclic rotations preserve the trace.
