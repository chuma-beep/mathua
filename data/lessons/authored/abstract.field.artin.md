# Artin's theorem

Artin's theorem runs the fundamental theorem of Galois theory backwards. Instead of starting with a Galois extension and reading off its group, it starts with a finite group of automorphisms of a field and produces a Galois extension whose group is exactly that group. The fixed field is the base, the degree is the group order, and separability is a conclusion rather than a hypothesis.

## Fixed fields and automorphisms

**Definition.** Let \(E\) be a field. Write \(\mathrm{Aut}(E)\) for the group of field automorphisms of \(E\), with composition as the operation. For a subgroup \(G \le \mathrm{Aut}(E)\), the **fixed field** is

\[
E^G = \{\, a \in E : \sigma(a) = a \text{ for every } \sigma \in G \,\}.
\]

The set \(E^G\) is a subfield. It contains \(0\) and \(1\), and if \(a, b \in E^G\) then \(\sigma(a \pm b) = \sigma(a) \pm \sigma(b) = a \pm b\) and \(\sigma(ab) = ab\) for every \(\sigma \in G\). When \(b \ne 0\),

\[
\sigma(b^{-1}) = \sigma(b)^{-1} = b^{-1},
\]

so \(b^{-1} \in E^G\) as well. The fixed field is therefore the largest subfield of \(E\) on which every element of \(G\) acts as the identity.

For a subfield \(F \subseteq E\), the **relative automorphism group** is

\[
\mathrm{Gal}(E/F) = \{\, \sigma \in \mathrm{Aut}(E) : \sigma(a) = a \text{ for every } a \in F \,\}.
\]

It is the subgroup of automorphisms that fix \(F\) pointwise. The degree \([E:F]\) is the dimension of \(E\) as a vector space over \(F\). An algebraic extension \(E/F\) is **Galois** when \(F = E^{\mathrm{Gal}(E/F)}\), that is when the only elements fixed by every \(F\)-automorphism are the elements of \(F\). For a finite extension this is equivalent to being normal and separable, and it is also equivalent to \(| \mathrm{Gal}(E/F) | = [E:F]\).

A finite subgroup of \(\mathrm{Aut}(E)\) is a group of automorphisms by definition, so its action on \(E\) is faithful. This matters in the last section, where an arbitrary group action is allowed to have a kernel.

**Example.** Let \(E = \mathbb{C}(x)\) and let \(\sigma\) be the automorphism induced by \(x \mapsto -x\), with \(\sigma\) fixing \(\mathbb{C}\). The group \(G = \{1, \sigma\}\) has order \(2\). Every element of \(\mathbb{C}(x^2)\) is fixed by \(\sigma\), so \(\mathbb{C}(x^2) \subseteq E^G\). Conversely, write a fixed rational function as \(f(x) = p(x)/q(x)\) with \(p\) and \(q\) coprime. The condition \(f(-x) = f(x)\) gives

\[
p(-x)q(x) = p(x)q(-x).
\]

Coprimality forces \(p(-x) = c\,p(x)\) and \(q(-x) = c\,q(x)\) for one constant \(c\). Comparing leading coefficients gives \(c = (-1)^{\deg p} = (-1)^{\deg q}\), so \(p\) and \(q\) have the same parity. If both are odd, then \(p(x) = x p_1(x^2)\) and \(q(x) = x q_1(x^2)\), so \(p\) and \(q\) share the factor \(x\), contradicting coprimality. Hence both are even and \(f \in \mathbb{C}(x^2)\).

## The theorem and the degree

**Theorem (Artin).** Let \(E\) be a field and let \(G\) be a finite subgroup of \(\mathrm{Aut}(E)\) of order \(n\). Then \(E/E^G\) is a Galois extension, \([E:E^G] = n\), and \(\mathrm{Gal}(E/E^G) = G\).

The proof below is a derivation of the degree from two inequalities, one for each direction. The theorem has three separate hypotheses. The group must consist of automorphisms, not just endomorphisms or bijections of the underlying set. The group must be finite. The base field must be the fixed field \(E^G\), not some smaller subfield chosen in advance. No separability or normality assumption is made on \(E/E^G\), because the theorem proves both.

The proof rests on a lemma about automorphisms.

**Lemma (Dedekind independence).** Let \(\sigma_1, \dots, \sigma_n\) be distinct field homomorphisms \(E \to E\). If \(c_1, \dots, c_n \in E\) satisfy

\[
\sum_{i=1}^{n} c_i \sigma_i(x) = 0 \quad \text{for every } x \in E,
\]

then \(c_1 = \dots = c_n = 0\).

*Proof.* Induct on \(n\). For \(n = 1\), evaluate at \(x = 1\) to get \(c_1 = 0\). For \(n > 1\), choose \(a \in E\) with \(\sigma_1(a) \ne \sigma_2(a)\). Subtract the relation at \(ax\) from \(\sigma_1(a)\) times the relation at \(x\):

\[
0 = \sigma_1(a)\sum_i c_i \sigma_i(x) - \sum_i c_i \sigma_i(a)\sigma_i(x)
= \sum_{i=2}^{n} c_i \bigl(\sigma_1(a) - \sigma_i(a)\bigr)\sigma_i(x).
\]

The first term vanishes because \(\sigma_1(a) - \sigma_1(a) = 0\). The remaining homomorphisms \(\sigma_2, \dots, \sigma_n\) are distinct, so the induction hypothesis gives \(c_i(\sigma_1(a) - \sigma_i(a)) = 0\) for every \(i \ge 2\). In particular \(c_2 = 0\), since \(\sigma_1(a) \ne \sigma_2(a)\). The original relation now has only the terms \(i \ne 2\), and induction on the remaining \(n-1\) distinct homomorphisms gives every coefficient zero. \(\square\)

*Proof of the theorem.* Write \(G = \{\sigma_1, \dots, \sigma_n\}\) and \(F = E^G\). First show \(n \le [E:F]\). If the degree is infinite there is nothing to prove. If \([E:F] = m < n\), choose a basis \(e_1, \dots, e_m\) of \(E\) over \(F\). The \(n \times m\) matrix \(\bigl(\sigma_i(e_j)\bigr)\) has rank at most \(m < n\), so there is a nonzero vector \((c_1, \dots, c_n) \in E^n\) with

\[
\sum_{i=1}^{n} c_i \sigma_i(e_j) = 0
\]

for every \(j\). For \(x = \sum_j a_j e_j\) with \(a_j \in F\), linearity gives

\[
\sum_i c_i \sigma_i(x) = \sum_j a_j \sum_i c_i \sigma_i(e_j) = 0.
\]

Thus \(\sum_i c_i \sigma_i\) is the zero map, contradicting the lemma. Hence \(n \le [E:F]\).

Next show \([E:F] \le n\). Suppose there are \(m > n\) elements \(\omega_1, \dots, \omega_m\) linearly independent over \(F\). The \(n \times m\) matrix \(\bigl(\sigma_i(\omega_j)\bigr)\) has rank at most \(n < m\), so there is a nonzero vector \(c = (c_1, \dots, c_m) \in E^m\) with

\[
\sum_{j=1}^{m} c_j \sigma_i(\omega_j) = 0
\]

for every \(i\). Among all such vectors choose one with the fewest nonzero entries, and relabel so that \(c_1 \ne 0\). For \(\tau \in G\), the vector \(\tau(c) = (\tau(c_1), \dots, \tau(c_m))\) is also a solution, because \(\tau \sigma_i\) runs through \(G\) as \(i\) varies and \(\tau\) is injective. If \(c\) and \(\tau(c)\) were linearly independent, then

\[
c - \frac{c_1}{\tau(c_1)} \tau(c)
\]

would be a nonzero solution with first coordinate zero, hence with a strictly smaller support than \(c\). That contradicts the minimality of \(c\). Therefore \(c\) and \(\tau(c)\) are linearly dependent for every \(\tau \in G\). Since \(c \ne 0\), there is a nonzero \(\mu_\tau \in E\) with \(\tau(c) = \mu_\tau c\).

Comparing coordinates gives \(\tau(c_j) = \mu_\tau c_j\) for every \(j\), so

\[
\tau\!\left(\frac{c_j}{c_1}\right) = \frac{c_j}{c_1}.
\]

Hence every ratio \(c_j/c_1\) lies in \(F\). Dividing the defining relation by \(c_1\) and taking the row with \(\sigma_i = \mathrm{id}\) gives

\[
\sum_{j=1}^{m} \frac{c_j}{c_1} \omega_j = 0,
\]

a nontrivial relation among the \(\omega_j\) with coefficients in \(F\). This contradicts the independence of the \(\omega_j\) over \(F\), so \([E:F] \le n\).

The two inequalities give \([E:F] = n\). Since \(G \le \mathrm{Gal}(E/F)\), Dedekind independence applied to a basis of \(E\) over \(F\) also shows \(|\mathrm{Gal}(E/F)| \le [E:F] = n\), so \(\mathrm{Gal}(E/F) = G\).

It remains to see that \(E/F\) is Galois. Take \(\alpha \in E\) and let \(\alpha_1, \dots, \alpha_r\) be the distinct elements of the orbit \(G \cdot \alpha\), with \(r \le n\). The polynomial

\[
P_\alpha(t) = \prod_{i=1}^{r} (t - \alpha_i)
\]

has coefficients that are symmetric functions of the orbit, so every \(\tau \in G\) permutes the \(\alpha_i\) and fixes those coefficients. Hence \(P_\alpha \in F[t]\). It is monic, has degree \(r \le n\), has distinct roots and satisfies \(P_\alpha(\alpha) = 0\). Therefore every element of \(E\) is algebraic and separable over \(F\), and its minimal polynomial divides \(P_\alpha\), so it splits over \(E\). The extension is normal and separable, hence Galois. \(\square\)

**Example.** Continue with \(E = \mathbb{C}(x)\), \(G = \{1, \sigma\}\) and \(\sigma(x) = -x\). The theorem gives

\[
[\mathbb{C}(x) : \mathbb{C}(x^2)] = 2,
\]

and the parity argument above identifies the fixed field as \(\mathbb{C}(x^2)\). The minimal polynomial of \(x\) over \(\mathbb{C}(x^2)\) is \(t^2 - x^2\), which is irreducible because \(x \notin \mathbb{C}(x^2)\).

The same computation works for a cyclic scaling group. If \(\zeta\) is a primitive \(m\)-th root of unity and \(\sigma(x) = \zeta x\), then \(G = \langle \sigma \rangle\) has order \(m\) and \(E^G = \mathbb{C}(x^m)\), so the degree is \(m\). The invariant rational functions are exactly the rational functions in \(x^m\), by the same argument on the exponents that occur in a Laurent monomial.

## The converse and the finite hypothesis

The **converse** is the fixed-field half of the fundamental theorem of Galois theory. If \(L/K\) is a finite Galois extension and \(G = \mathrm{Gal}(L/K)\), then \(L^G = K\) and \([L:K] = |G|\). Artin's theorem supplies the other direction, so finite Galois extensions of \(K\) are exactly the extensions \(L/L^G\) obtained from a finite subgroup \(G \le \mathrm{Aut}(L)\) with \(K = L^G\). The correspondence is

\[
\{\, \text{finite subgroups } G \le \mathrm{Aut}(L) \,\}
\;\longleftrightarrow\;
\{\, \text{finite Galois extensions } L/L^G \,\}.
\]

**Counterexample (finiteness cannot be dropped).** Let \(E = \mathbb{Q}(x)\) and let \(G = \mathrm{Aut}_{\mathbb{Q}}(E)\), the group of automorphisms fixing \(\mathbb{Q}\). Every such automorphism is a Möbius transformation

\[
x \mapsto \frac{ax+b}{cx+d}, \qquad a,b,c,d \in \mathbb{Q}, \quad ad-bc \ne 0,
\]

so \(G \cong \mathrm{PGL}_2(\mathbb{Q})\), which is infinite. An automorphism is determined by the image of \(x\), and invertibility forces that image to have degree one, which is why every automorphism has this form. A rational function fixed by \(x \mapsto x+1\) is constant, because a nonconstant rational function has finite fibres and a nonzero period would give infinitely many preimages of one value. Hence \(E^G = \mathbb{Q}\). The extension \(\mathbb{Q}(x)/\mathbb{Q}\) has infinite degree, so the conclusion \([E:E^G] = |G|\) has no finite content here. The theorem needs a finite group.

**Non-faithful actions.** Artin's hypothesis is a subgroup of \(\mathrm{Aut}(E)\), so the action is faithful by construction. If a finite group \(G\) acts on \(E\) through a homomorphism \(\rho : G \to \mathrm{Aut}(E)\) with kernel \(K\), the theorem applies to the image \(\rho(G)\), not to \(G\). The fixed field satisfies

\[
E^G = E^{\rho(G)}, \qquad \mathrm{Gal}(E/E^G) \cong \rho(G) \cong G/K,
\]

and the first isomorphism theorem gives \(|G| = |K|\,|\rho(G)|\).

For example, the group of order two acts on \(\mathbb{C}(x)\) by the identity map. Its fixed field is all of \(\mathbb{C}(x)\), and the Galois group of \(\mathbb{C}(x)\) over itself is trivial, not the group of order two. The sentence "Artin's theorem builds a Galois extension from any finite group action" is therefore false unless the action is faithful or the group is replaced by its image.

**Misconception.** The equality \([E:E^G] = |G|\) is not a counting accident about orbits. It uses that \(G\) consists of field automorphisms and that \(E^G\) is defined by fixing every element of \(E\), not by taking invariants of some smaller set of generators. A finite group of ring endomorphisms that are not automorphisms need not produce a Galois extension at all. The theorem is a statement about the pair \((E,G)\), and both parts of that pair carry hypotheses.


## Connections and related ideas

Artin's theorem is the converse half of the fundamental theorem of Galois theory. Combined with the fundamental theorem, it identifies finite Galois extensions of \(K\) with finite subgroups \(G \le \mathrm{Aut}(L)\) whose fixed field is \(K\). It also explains why the Galois group of a splitting field has order equal to the degree: apply the theorem to the group of automorphisms and compare fixed fields. Dedekind independence reappears whenever characters of a group are proved linearly independent, which is the same lemma used here in the proof of the degree statement.
