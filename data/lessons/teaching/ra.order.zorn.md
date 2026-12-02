# Zorn's Lemma

## Partial orders

A partial order is a relation that is reflexive, antisymmetric and transitive. A chain is a subset in which every two elements are comparable, and an upper bound of a subset is an element of the ambient set that lies above every member of the subset. These three ideas are enough to state the lemma precisely.

Finite partial orders already display the phenomenon: a chain of divisors of a number has an upper bound, namely the number itself. Zorn's lemma extends that observation to orders that need not be finite, provided every chain has an upper bound.

## Maximal elements

An element is maximal when no strictly larger element exists. Maximal does not mean largest: a partial order can have several maximal elements that are incomparable. In the divisibility order on the positive integers, the maximal elements below a fixed number are its maximal proper divisors.

Zorn's lemma says that if every chain has an upper bound, then a maximal element exists. The hypothesis is checked chain by chain, which is often easier than constructing a maximal element directly. The lemma is equivalent to the axiom of choice in the usual foundations.

## An application

A typical application builds a maximal object by taking the union of a chain of smaller objects. If the union remains inside the class under study, the chain has an upper bound and the lemma supplies a maximal member. This pattern proves the existence of maximal ideals, bases and maximal independent sets.

To use the lemma safely, verify that the union of an arbitrary chain still satisfies every required property. A union of nested independent sets is independent, while a union of nested finite sets can be infinite. The verification step is where most proofs succeed or fail.

## Theorem (Zorn's lemma)

Let $(P, \le)$ be a nonempty partially ordered set in which every chain has an upper bound in $P$. Then $P$ has a maximal element.

## Proof

Well order $P$ and build a chain by transfinite recursion: having chosen $c_\alpha$, let $c_{\alpha+1}$ be some element of $P$ strictly above $c_\alpha$ if one exists, and stop if none exists. If the construction never stops it produces a strictly increasing map from the ordinals into $P$. Because $P$ is a set, this is impossible: the ordinals are a proper class, so there are more of them than elements of $P$, and a strictly increasing map is injective. So the construction stops at some stage, and the last chosen element is maximal: nothing lies strictly above it.

## Worked example

Use Zorn to show every vector space has a basis.

**Step 1.** Take $P$ to be the set of linearly independent subsets of $V$, ordered by inclusion.

**Step 2.** A chain of independent sets has union $U$ that is independent: a finite dependence in $U$ involves finitely many vectors, all lying in one member of the chain, where it would already be a dependence.

**Step 3.** So every chain has an upper bound $U$, and Zorn gives a maximal independent set $B$.

**Answer.** $B$ is a basis: if some $v$ were outside its span, $B \cup \{v\}$ would be independent and larger, contradicting maximality.

**Check.** Independence gives no redundant vector and maximality gives spanning, which are the two defining properties of a basis.

### Counterexample

The hypothesis cannot be dropped. In $P = (0,1)$ with the usual order, the chain $(0,1)$ itself has no upper bound inside $P$, and $P$ has no maximal element. In $P = \mathbb{N}$ with the usual order every chain is bounded above, but there is no maximal element either, because the chain $\mathbb{N}$ has no upper bound in $\mathbb{N}$; in both cases the failure is the missing upper bound, not the conclusion.
