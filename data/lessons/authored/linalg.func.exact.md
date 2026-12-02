# Exact sequences of maps

An exact sequence is a chain of linear maps in which the image of each map equals the kernel of the next. Exactness packages kernels, images and quotients into one diagram.

## Exactness

At each interior node the image equals the kernel. At the ends, exactness says a map is injective or surjective.

## Dimension

For a finite exact sequence the alternating sum of dimensions is zero. This generalises rank-nullity and computes Euler characteristics.

## Splitting

A short exact sequence splits when a section exists. Over vector spaces every short exact sequence splits, so every quotient is a direct summand.

To check your understanding, check image equals kernel, write the alternating sum and find a section.

Exact sequences are the bookkeeping device that turns diagram chases into dimension counts.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (exact sequences encode rank-nullity)

A sequence $\cdots\to V_{k+1}\xrightarrow{T_{k+1}}V_k\xrightarrow{T_k}V_{k-1}\to\cdots$ is exact at $V_k$ when $\mathrm{im}\,T_{k+1}=\ker T_k$. For a short exact sequence $0\to U\xrightarrow{i}V\xrightarrow{\pi}W\to0$ one has $\dim V=\dim U+\dim W$.

## Proof

Exactness at $U$ says $i$ is injective, at $W$ says $\pi$ is surjective, and at $V$ says $\mathrm{im}\,i=\ker\pi$. By rank-nullity applied to $\pi$, $\dim V=\dim\ker\pi+\dim\mathrm{im}\,\pi=\dim\mathrm{im}\,i+\dim W=\dim U+\dim W$, using injectivity of $i$ for the last step. This is the linear-algebra shadow of the first isomorphism theorem, $V/\ker\pi\cong W$.

## Worked example

Let $i:\mathbb R^2\to\mathbb R^4$, $i(x,y)=(x,y,0,0)$, and $\pi:\mathbb R^4\to\mathbb R^2$, $\pi(a,b,c,d)=(c,d)$.

**Step 1.** $i$ is injective, so the sequence is exact at $\mathbb R^2$ on the left.

**Step 2.** $\ker\pi=\{(a,b,0,0)\}=\mathrm{im}\,i$, so it is exact in the middle.

**Step 3.** $\pi$ is onto, so exact on the right; $2+2=4$.

**Answer.** $0\to\mathbb R^2\to\mathbb R^4\to\mathbb R^2\to0$ is exact.

**Check.** $\pi(i(x,y))=\pi(x,y,0,0)=(0,0)$, consistent with $\mathrm{im}\,i\subseteq\ker\pi$, and the dimensions add.

### Common mistake

Writing a sequence that is exact at every space but using maps that fail it at one spot; exactness is a pointwise condition, not a global one.
