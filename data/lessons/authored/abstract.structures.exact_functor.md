# Exact functors

An exact functor preserves short exact sequences. Left exact functors preserve kernels and right exact functors preserve cokernels.

## Definition

A functor is exact when it sends every short exact sequence to a short exact sequence.

## One-sided

A left exact functor preserves the kernel sequence, and a right exact functor preserves the cokernel sequence.

## Terms

A sequence with n terms stays a sequence with n terms under an exact functor.

To check your understanding, apply the functor, keep the kernel and count the terms.

Exactness is preservation of the shape of short exact sequences.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Left and right exact functors)

An additive functor $F$ is left exact if it preserves kernels, so $0 \to A \to B \to C$ exact gives $0 \to FA \to FB \to FC$ exact; it is right exact if it preserves cokernels. The functor $\operatorname{Hom}(M, -)$ is left exact, and $-\otimes M$ is right exact.

## Proof

For $\operatorname{Hom}(M,-)$, a map $M \to A$ composed into $B$ lands in the kernel of $B \to C$ exactly when the composite to $C$ is zero, so the induced sequence on Hom sets is exact at $\operatorname{Hom}(M,B)$ and injective at $\operatorname{Hom}(M,A)$. Right exactness of the tensor product follows from the universal property together with the fact that the tensor product is a quotient of the free module, so cokernels are preserved.

## Worked example

Apply $\operatorname{Hom}(\mathbb{Z}/2, -)$ to $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$.

**Step 1.** $\operatorname{Hom}(\mathbb{Z}/2,\mathbb{Z}) = 0$, since $\mathbb{Z}$ is torsion-free.

**Step 2.** $\operatorname{Hom}(\mathbb{Z}/2,\mathbb{Z}/2) = \mathbb{Z}/2$.

**Step 3.** The induced sequence is $0 \to 0 \to 0 \to \mathbb{Z}/2$, exact but not surjective at the left end.

**Answer.** The functor is left exact and fails to be exact, detecting the torsion.

**Check.** The failure of exactness at the right is exactly the Ext group $\operatorname{Ext}^1(\mathbb{Z}/2,\mathbb{Z}) \cong \mathbb{Z}/2$, the measure of the obstruction.

### Counterexample

Not every additive functor is exact, and the failure is the interesting part. The functor $-\otimes \mathbb{Z}/2$ applied to $0 \to \mathbb{Z} \xrightarrow{2}\mathbb{Z} \to \mathbb{Z}/2 \to 0$ gives $0 \to \mathbb{Z}/2 \xrightarrow{0} \mathbb{Z}/2 \to \mathbb{Z}/2 \to 0$, which is not exact at the first spot since the map is zero. Preserving cokernels does not give preserving kernels, and the two exactness notions are genuinely different.
