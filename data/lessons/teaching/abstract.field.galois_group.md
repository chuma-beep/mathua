# Galois groups of polynomials

Fix a field \(K\), a nonconstant \(f \in K[x]\) and a splitting field \(L\) of \(f\) over \(K\): the smallest extension in which \(f\) factors into linear factors. The **Galois group** of \(f\) is
\[
\operatorname{Gal}(f/K) = \operatorname{Aut}_K(L),
\]
the group of field automorphisms of \(L\) that fix every element of \(K\). Each automorphism permutes the roots of \(f\), because \(f(\sigma(r)) = \sigma(f(r)) = 0\), and an automorphism of \(L\) is determined by its values on the roots, so \(\operatorname{Gal}(f/K)\) is a subgroup of the permutations of the \(n = \deg f\) roots. The group is the symmetry of the roots that is visible over \(K\): relations with coefficients in \(K\) must be preserved.

## Worked: x^2 - 2 gives Z_2

For \(f = x^2 - 2\) over \(\mathbb{Q}\), the splitting field is \(L = \mathbb{Q}(\sqrt{2})\) and \([L : \mathbb{Q}] = 2\), with basis \(1, \sqrt{2}\). An automorphism fixes \(\mathbb{Q}\), so it sends \(\sqrt{2}\) to a root of \(x^2 - 2\), that is to \(\sqrt{2}\) or \(-\sqrt{2}\), and either choice extends to an automorphism. There are exactly two elements, the identity and the conjugation \(\sigma(a + b\sqrt{2}) = a - b\sqrt{2}\), so
\[
\operatorname{Gal}(x^2-2/\mathbb{Q}) \cong \mathbb{Z}/2.
\]
The root \(\sqrt{2}\) is not fixed by \(\sigma\), which is why the group is not trivial: the polynomial does not split over \(\mathbb{Q}\).

## Worked: x^3 - 2 gives S_3

For \(f = x^3 - 2\) over \(\mathbb{Q}\), let \(a = \sqrt[3]{2}\) be the real root and \(\omega = e^{2\pi i/3}\). The roots are
\[
a, \quad a\omega, \quad a\omega^2,
\]
and the splitting field is \(L = \mathbb{Q}(a, \omega)\). The degree is \([L:\mathbb{Q}] = [\mathbb{Q}(a):\mathbb{Q}] \cdot [\mathbb{Q}(a,\omega):\mathbb{Q}(a)] = 3 \cdot 2 = 6\), because \(x^3 - 2\) is irreducible by Eisenstein and \(\omega\) satisfies \(x^2 + x + 1\) over \(\mathbb{Q}(a)\), which is real and therefore does not contain \(\omega\).

Since \(|\operatorname{Gal}(f/\mathbb{Q})| = [L:\mathbb{Q}] = 6\) for a splitting field of a separable polynomial, the group has six elements and injects into \(S_3\), so it is all of \(S_3\). It is still worth writing the two generators down, because the claim is that both kinds of permutation occur.

- Conjugation \(\tau(\omega) = \omega^2\), \(\tau(a) = a\) fixes \(a\) and swaps \(a\omega\) and \(a\omega^2\). On the three roots it is the transposition \((a\omega\ a\omega^2)\).
- The map \(\sigma(a) = a\omega\), \(\sigma(\omega) = \omega\) fixes \(\omega\) and cycles the roots: \(a \mapsto a\omega \mapsto a\omega^2 \mapsto a\). It is a \(\mathbb{Q}\)-automorphism of \(L = \mathbb{Q}(a,\omega)\), not of \(\mathbb{Q}[a]\), given by the isomorphism extension theorem applied to \(a \mapsto a\omega\) while fixing \(\omega\); it is the 3-cycle \((a\ a\omega\ a\omega^2)\).

The transposition and the 3-cycle generate \(S_3\), and \(\sigma\tau \ne \tau\sigma\), so the group is nonabelian. The degree count alone would only give an order, not the structure; exhibiting the cycle is what identifies the group.

**Example.** For \(x^3 - 3x + 1\) over \(\mathbb{Q}\), the discriminant below is a square, the group is the alternating group \(A_3 \cong \mathbb{Z}/3\), and every nontrivial automorphism cycles the three real roots.

## Discriminants detect A_n

Let \(f\) be separable of degree \(n\) with roots \(r_1, \dots, r_n\) in a splitting field \(L\), and assume \(\operatorname{char} K \ne 2\). Define
\[
\Delta = \prod_{i<j} (r_i - r_j)^2 \in K, \qquad \delta = \prod_{i<j} (r_i - r_j).
\]
The discriminant \(\Delta\) is fixed by every permutation of the roots, hence lies in \(K\); \(\delta\) changes sign under an odd permutation.

**Theorem.** With these hypotheses, \(\operatorname{Gal}(f/K) \subseteq A_n\) if and only if \(\Delta\) is a square in \(K\).

*Proof of the easy direction.* Suppose \(\Delta = c^2\) with \(c \in K\). Then \(\delta = \pm c\), so \(\delta \in K\). Every \(\sigma \in \operatorname{Gal}(f/K)\) fixes \(K\), hence fixes \(\delta\), hence induces an even permutation of the roots. Therefore the group lies in \(A_n\).

The converse uses the Galois correspondence: if the group lies in \(A_n\), then \(\delta\) is fixed by the whole group, so \(\delta\) lies in the fixed field of \(\operatorname{Gal}(L/K)\), which is \(K\) because \(L/K\) is Galois; hence \(\Delta = \delta^2\) is a square. The hypothesis that \(L/K\) is Galois is what makes the fixed field exactly \(K\), and separability is what makes the group act faithfully on the roots.

**Example.** For \(x^3 - 2\), \(\Delta = -108 = -27 \cdot 4\), which is not a square in \(\mathbb{Q}\), so the group is not contained in \(A_3\); it is \(S_3\), matching the computation above. For \(x^2 - 2\), \(\Delta = 8\), again not a square, so the transposition is odd. For \(x^2 - 5x + 6 = (x-2)(x-3)\), \(\Delta = 1\) is a square and the group is trivial, since the polynomial already splits over \(\mathbb{Q}\).

## Theorem (Order of the Galois group)

Let $L/K$ be a finite Galois extension with group $G = \operatorname{Gal}(L/K)$. Then $|G| = [L:K]$, and the fixed field of $G$ is exactly $K$. Conversely, if $|G| = [L:K]$ and $K$ is the fixed field, the extension is Galois.

## Proof

For a finite Galois extension, the extension is normal and separable, so by the primitive element theorem $L = K(\alpha)$ with $\alpha$ having minimal polynomial $f$ of degree $n = [L:K]$ whose roots all lie in $L$ and are distinct. Each element of $G$ sends $\alpha$ to a root of $f$, and every root arises from exactly one automorphism, since $L$ is generated by $\alpha$. Hence $|G| \le n$ with equality, and the fixed field statement follows from the fundamental theorem of Galois theory.

## Worked example

Compute $\operatorname{Gal}(\mathbb{Q}(\sqrt2,\sqrt3)/\mathbb{Q})$.

**Step 1.** The extension has degree $4$, with basis $1, \sqrt2, \sqrt3, \sqrt6$.

**Step 2.** An automorphism sends $\sqrt2 \mapsto \pm\sqrt2$ and $\sqrt3 \mapsto \pm\sqrt3$, independently.

**Step 3.** This gives four automorphisms, all of order $2$.

**Answer.** $G \cong C_2 \times C_2$, of order $4 = [L:K]$.

**Check.** The group has three subgroups of index $2$, corresponding to the three intermediate quadratic fields $\mathbb{Q}(\sqrt2)$, $\mathbb{Q}(\sqrt3)$ and $\mathbb{Q}(\sqrt6)$, as the Galois correspondence predicts.

### Counterexample

The order formula fails for non-Galois extensions, so normality is essential. For $L = \mathbb{Q}(\sqrt[3]{2})$ over $\mathbb{Q}$ the degree is $3$, but any automorphism must send $\sqrt[3]{2}$ to a root of $x^3 - 2$, and the other two roots are complex, so no nontrivial automorphism exists: $|\operatorname{Gal}(L/K)| = 1 \ne 3$. The extension is not normal, and the Galois group is too small to detect the degree.
