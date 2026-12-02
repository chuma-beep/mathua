# Inverse Laplace transforms

The inverse Laplace transform recovers a time function from its transform. Linearity and a short table cover most elementary cases.

## Match a transform pair

Recognise a transform that appears in the standard table. The inverse is the corresponding time function. Constants and powers of s are the most common entries.

## Invert a linear combination

Split the transform into a sum of table entries. Apply the inverse to each term separately. The result is the same linear combination in the time domain.

## Invert a shifted transform

A shift in s corresponds to multiplication by an exponential in time. Rewrite the transform with the shift separated from the table entry. The inverse is the table function times the exponential.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (inversion by partial fractions)

If $F=P/Q$ is a proper rational function with distinct simple poles $s_1,\dots,s_n$, then
$$\mathcal L^{-1}\{F\}(t)=\sum_{k=1}^{n}\frac{P(s_k)}{Q'(s_k)}e^{s_kt}.$$
For a pole of order $m$ the term is $e^{s_kt}$ times a polynomial of degree $m-1$.

## Proof

Write $F=\sum_k A_k/(s-s_k)$ with $A_k=\lim_{s\to s_k}(s-s_k)F(s)=P(s_k)/Q'(s_k)$ by l'Hopital, since $Q$ has a simple zero at $s_k$. Each term inverts to $A_ke^{s_kt}$ by the exponential transform, and the inverse is unique by Lerch's theorem, so the sum is the (continuous) original.

## Worked example

Invert $F(s)=\frac{1}{s^2+3s+2}$.

**Step 1.** $s^2+3s+2=(s+1)(s+2)$, so $F=\frac{A}{s+1}+\frac{B}{s+2}$.

**Step 2.** $A=1/(s+2)|_{s=-1}=1$, $B=1/(s+1)|_{s=-2}=-1$.

**Answer.** $f(t)=e^{-t}-e^{-2t}$.

**Check.** $\mathcal L\{e^{-t}-e^{-2t}\}=\frac1{s+1}-\frac1{s+2}=\frac{1}{(s+1)(s+2)}$, and $f(0)=0$.

### Common mistake

Inverting a sum term by term after failing to check properness. If $\deg P\ge\deg Q$, divide first, because the polynomial part inverts to impulses.
