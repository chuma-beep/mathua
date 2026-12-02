# Modular forms

A modular form is holomorphic on the upper half-plane and transforms in a prescribed way under modular substitutions.

## Identify the weight

The weight k controls the transformation factor. Under a modular substitution the form is multiplied by a power of the denominator. Eisenstein series E4 and E6 have weights 4 and 6.

## Apply the transformation

Substitute the modular transformation into the form. The weight determines the exponent. A form of odd weight with the full modular group must vanish.

## Read the q-expansion

The variable q is e to the 2 pi i z. The q-expansion is the Fourier expansion at the cusp. The constant term and the first coefficients encode arithmetic data.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Modular forms are determined by weight and the modular relation)

A holomorphic $f$ on the upper half-plane is a modular form of weight $k$ for $\mathrm{SL}_2(\mathbb{Z})$ when
$$f\!\left(\frac{az+b}{cz+d}\right)=(cz+d)^k f(z)\quad\text{for all }\begin{pmatrix}a&b\\c&d\end{pmatrix}\in \mathrm{SL}_2(\mathbb{Z}),$$
and it is a cusp form when additionally $f\to 0$ at $i\infty$. The Eisenstein series $E_4$ and $E_6$ have weights 4 and 6, and $\Delta=(E_4^3-E_6^2)/1728$ is a cusp form of weight 12 whose $q$-expansion begins $q-24q^2+252q^3-\cdots$; the space of weight-12 cusp forms is one-dimensional.

## Proof

Apply the relation to $\begin{pmatrix}1&1\\0&1\end{pmatrix}$: it reads $f(z+1)=f(z)$, so $f$ has a Fourier expansion $f(z)=\sum_n a_n q^n$ with $q=e^{2\pi i z}$. Apply it to $\begin{pmatrix}0&-1\\1&0\end{pmatrix}$: it reads $f(-1/z)=z^k f(z)$. The two generators produce all of $\mathrm{SL}_2(\mathbb{Z})$, so these two relations imply the general one. For $E_4$ and $E_6$ the absolute convergence of $\sum_{(m,n)\neq(0,0)}(mz+n)^{-k}$ for $k\ge 4$ justifies term-by-term differentiation and the transformation law follows from the same lattice being relabelled. The combination $E_4^3-E_6^2$ has weight 12 and vanishes at $i\infty$ because both series tend to 1 there, so it is a cusp form; the dimension formula for weight 12 gives a one-dimensional space, so $\Delta$ spans it.

## Worked example

Verify the first Fourier coefficient of $\Delta$.

**Step 1.** Write the normalised series $E_4=1+240q+2160q^2+\cdots$ and $E_6=1-504q-16632q^2+\cdots$.

**Step 2.** Cube and square to first order: $E_4^3=1+720q+\cdots$ and $E_6^2=1-1008q+\cdots$.

**Step 3.** Subtract: $E_4^3-E_6^2=(720+1008)q+\cdots=1728q+\cdots$.

**Step 4.** Divide by 1728: $\Delta=q+\cdots$, so $a_1=1$ and $\tau(i)=1$ for the normalised cusp form.

**Answer.** $\Delta=q-24q^2+252q^3-\cdots$, with leading coefficient $1$.

**Check.** The Euler product $\Delta=q\prod_{n\ge1}(1-q^n)^{24}$ has leading term $q$ and next coefficient $-24q^2$, matching the expansion, and the Ramanujan congruence $\tau(n)\equiv\sigma_{11}(n)\pmod{691}$ holds at $n=2$ with $\tau(2)=-24$ and $\sigma_{11}(2)=2049\equiv -24 \pmod{691}$.

### Common mistake

Assuming the weight is a free choice. The relations force $k$ even and $k\ge 4$ for nonzero holomorphic forms: a weight-2 form would have to satisfy $f(-1/z)=z^2f(z)$, and combined with the compactification argument no nonzero holomorphic example exists, which is why $E_2$ is only quasimodular.
