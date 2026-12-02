# Tychonoff's theorem

## Arbitrary Products

Tychonoff's theorem states that an arbitrary product of compact spaces is compact in the product topology. The product may be infinite, even uncountable. This is one of the most used theorems in general topology.

The finite case follows from the tube lemma and is elementary. The infinite case needs a choice principle, and in fact the theorem is equivalent to the axiom of choice over the usual axioms of set theory.

The product topology is essential. The box topology is finer and the theorem fails for it. An infinite product of compact spaces can fail to be compact in the box topology, so the choice of topology is part of the statement.

## The Finite Intersection Property

A space is compact exactly when every family of closed sets with the finite intersection property has nonempty intersection. Tychonoff's theorem is usually proved by applying this criterion to a family of closed sets in the product.

The proof extends the family to an ultrafilter or a maximal family with the finite intersection property. Each coordinate projection then has a cluster point by compactness of the factor, and the tuple of cluster points lies in every set of the family.

The finite intersection property formulation is often the most convenient one in applications. It turns compactness into a statement about consistency of finite subsystems, which is why compactness appears in model theory and in the theory of profinite groups.

## Consequences

Tychonoff's theorem implies that the Hilbert cube is compact and that arbitrary products of closed intervals are compact. It gives compactness of profinite groups and of Stone spaces, which are central in algebra and logic.

It also implies the Banach-Alaoglu theorem in functional analysis, after translating weak-star compactness into compactness of a product of disks. That application shows how a point-set theorem can carry real analytic weight.

The theorem is not constructive. It gives existence of cluster points without producing them. In concrete problems one usually combines it with a description of the compact set as a product of simpler compact sets.

## Theorem

**Theorem (Tychonoff).** Let \(\{X_\alpha\}_{\alpha \in A}\) be a family of compact spaces. Then the product \(\prod_{\alpha} X_\alpha\) with the product topology is compact, for arbitrary index sets \(A\). The statement is equivalent over ZF to the axiom of choice.

## Proof

The proof uses the Alexander subbase lemma: if every cover of a space by members of a subbase has a finite subcover, the space is compact. The product topology has as a subbase the cylinder sets \(\pi_\alpha^{-1}(U_\alpha)\) for open \(U_\alpha \subseteq X_\alpha\). Let \(\mathcal{S}\) be a cover of the product by subbase sets, and suppose it has no finite subcover. Then \(\mathcal{S}\) can be extended to a maximal family \(\mathcal{M} \supseteq \mathcal{S}\) with no finite subcover, by Zorn's lemma. For each \(\alpha\), the collection of open \(U\) with \(\pi_\alpha^{-1}(U) \in \mathcal{M}\) cannot cover \(X_\alpha\), since a finite subcover there would give a finite subcover of \(\mathcal{M}\). Pick \(x_\alpha\) outside that union, for each \(\alpha\). The point \(x = (x_\alpha)\) is not covered by \(\mathcal{M}\): if \(\pi_\alpha^{-1}(U) \in \mathcal{M}\) contained \(x\), then \(x_\alpha \in U\), contradicting the choice. That contradicts \(\mathcal{M}\) covering the product, so a finite subcover exists.

## Worked example

Let \(X = \{0,1\}^{\mathbb{N}}\) with the product topology, which is the Cantor set. Show compactness directly for sequences. Take a sequence \(x^{(n)} \in X\). Infinitely many \(n\) share the value of the first coordinate; pass to that subsequence. Within it, infinitely many share the second coordinate; pass to a further subsequence. Continuing, take the diagonal subsequence \(x^{(n_k)}\) whose \(k\)-th term lies in the \(k\)-th nested subsequence. Its coordinates stabilise one at a time, so it converges in the product topology.

**Answer.** Every sequence has a convergent subsequence, matching compactness of \(\{0,1\}^{\mathbb{N}}\).

**Check.** The diagonal trick works because a basic neighbourhood constrains only finitely many coordinates, and after finitely many thinning steps all of them are fixed.

### Counterexample

Compact does not imply sequentially compact in general, which is why the example above needed a special argument. The space \(\{0,1\}^{[0,1]}\) is compact by Tychonoff, but the sequence of characteristic functions of \(\{r\}\) for an enumeration \(r\) of \([0,1]\) has no convergent subsequence: convergence in the product topology would force the indicator functions to stabilise on every coordinate, and any subsequence still vanishes at infinitely many of its own coordinates. So sequences do not detect compactness for uncountable products.
