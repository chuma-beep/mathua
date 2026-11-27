# Topological spaces

A topological space is a set together with a chosen family of subsets called open sets. The family must contain the empty set and the whole set, must be closed under arbitrary unions and must be closed under finite intersections. Those three requirements are the whole definition, and every construction in point-set topology is built from them. The definition is deliberately sparse: it never mentions distance, so the same set can carry many different topologies and the choice of topology is part of the structure.

## Topologies and the space

**Definition.** Let \(X\) be a set and let \(\mathcal{P}(X)\) be its power set. A **topology** on \(X\) is a family \(\tau \subseteq \mathcal{P}(X)\) such that

1. \(\varnothing \in \tau\) and \(X \in \tau\);
2. if \(\{U_i\}_{i \in I}\) is any family of members of \(\tau\), then \(\bigcup_{i \in I} U_i \in \tau\);
3. if \(U_1, \dots, U_n \in \tau\) for some finite \(n\), then \(\bigcap_{i=1}^{n} U_i \in \tau\).

A **topological space** is a pair \((X,\tau)\). A subset \(U \subseteq X\) is **open** when \(U \in \tau\). The ambient set \(X\) is part of the data: the same family of subsets cannot be a topology without a specified universe, because the requirement \(X \in \tau\) depends on \(X\).

The empty union is \(\varnothing\), and the empty intersection is \(X\). The clauses therefore include the two endpoint requirements automatically, but they are listed separately because they are the two checks that are easiest to forget.

The definition says **finite** intersections, not arbitrary ones. This asymmetry is not an accident. Arbitrary unions of open sets must stay open because openness is a local property: a point belongs to a union if it belongs to one member. Arbitrary intersections can shrink a set to a point, and a point need not be open. In \(\mathbb{R}\) with the usual topology,

\[
\bigcap_{n=1}^{\infty} \left(-\frac{1}{n}, \frac{1}{n}\right) = \{0\},
\]

and \(\{0\}\) is not open. The finite intersection clause is the strongest one that survives this example.

**Example (discrete and indiscrete).** For any set \(X\), the **discrete topology** is \(\tau_{\mathrm{disc}} = \mathcal{P}(X)\), and the **indiscrete topology** is \(\tau_{\mathrm{ind}} = \{\varnothing, X\}\). Both satisfy the axioms. The discrete topology has \(2^{|X|}\) open sets. The indiscrete topology has two open sets when \(X \ne \varnothing\) and one open set when \(X = \varnothing\), because then \(\varnothing = X\). The count \(2\) for the indiscrete topology therefore has an edge case at the empty set.

**Example (particular point).** Fix \(p \in X\), with \(X \ne \varnothing\), and define

\[
\tau_p = \{\varnothing\} \cup \{\, U \subseteq X : p \in U \,\}.
\]

This is a topology. The empty set is included and \(X\) contains \(p\). An arbitrary union is empty if every member is empty, and otherwise contains \(p\) because at least one member does. A finite intersection is empty if one member is empty, and otherwise every member contains \(p\), so the intersection does. The count is a derivation from the definition, because each of the remaining points is either included or not. The number of open sets is

\[
|\tau_p| = 2^{|X|-1} + 1,
\]

because the open sets are \(\varnothing\) together with the subsets of \(X\) that contain \(p\).

**Example (excluded point).** With the same data, define

\[
\tau^p = \{X\} \cup \{\, U \subseteq X : p \notin U \,\}.
\]

This is also a topology. The set \(X\) is included and \(\varnothing\) omits \(p\). An arbitrary union is \(X\) if one member is \(X\), and otherwise omits \(p\). A finite intersection is \(X\) if every member is \(X\), and otherwise at least one member omits \(p\), so the intersection omits \(p\). The count is again \(2^{|X|-1}+1\).

**Example (cofinite).** On an infinite set \(X\), the **cofinite topology** consists of \(\varnothing\) and the sets whose complement is finite. For a nonempty family, arbitrary unions have complements equal to intersections of finite sets, which are finite, and the empty union is \(\varnothing\). Finite intersections have complements equal to finite unions of finite sets, which are finite, and the empty intersection is \(X\). In a \(T_1\) topology every singleton is closed, so every finite union of singletons is closed and its complement is open. Hence every \(T_1\) topology contains the cofinite topology, and the cofinite topology is the coarsest \(T_1\) topology on \(X\).

**Counterexample.** The family

\[
\{\varnothing, \{a\}, \{b\}, \{a,b,c\}\}
\]

on \(X = \{a,b,c\}\) contains \(\varnothing\) and \(X\), and it is closed under finite intersections, since \(\{a\} \cap \{b\} = \varnothing\). It is not a topology, because \(\{a\} \cup \{b\} = \{a,b\}\) is missing. Closure under finite intersections alone does not give closure under unions.

## Bases and subbases

Writing out every open set is impractical for most spaces. A **basis** for a topology on \(X\) is a family \(\mathcal{B} \subseteq \mathcal{P}(X)\) such that

1. for every \(x \in X\) there is \(B \in \mathcal{B}\) with \(x \in B\);
2. if \(x \in B_1 \cap B_2\) with \(B_1, B_2 \in \mathcal{B}\), then there is \(B_3 \in \mathcal{B}\) with \(x \in B_3 \subseteq B_1 \cap B_2\).

The topology **generated** by \(\mathcal{B}\) is the family of all unions of members of \(\mathcal{B}\), including the empty union. The two basis conditions are exactly what makes this family closed under finite intersections: the intersection of two basis elements is a union of basis elements by condition 2, and a finite intersection of unions is a union of finite intersections.

A **subbasis** is an arbitrary family \(\mathcal{S} \subseteq \mathcal{P}(X)\). The finite intersections of members of \(\mathcal{S}\), with the empty intersection interpreted as \(X\), form a basis. The topology generated by \(\mathcal{S}\) is the topology generated by that basis.

**Theorem.** Let \(\mathcal{S} \subseteq \mathcal{P}(X)\). The topology generated by \(\mathcal{S}\) is the smallest topology on \(X\) containing \(\mathcal{S}\). It exists and is unique.

*Proof.* The discrete topology contains \(\mathcal{S}\), so the collection of topologies containing \(\mathcal{S}\) is nonempty. The intersection of any nonempty collection of topologies on \(X\) is a topology: it contains \(\varnothing\) and \(X\), it is closed under unions because each member is, and it is closed under finite intersections for the same reason. Let \(\tau_{\mathcal{S}}\) be the intersection of all topologies containing \(\mathcal{S}\). It is a topology containing \(\mathcal{S}\), and it is contained in every topology that contains \(\mathcal{S}\), so it is the smallest one. Any topology containing \(\mathcal{S}\) contains every finite intersection of members of \(\mathcal{S}\) and therefore every union of such intersections, so it contains the topology generated by the basis. Hence the two descriptions agree. \(\square\)

The existence proof uses a **given** subbasis. An arbitrary condition on a topology need not have a coarsest solution. On \(X = \{a,b\}\), the condition that the topology is \(T_0\), so that some open set separates \(a\) and \(b\), is satisfied by

\[
\{\varnothing, \{a\}, X\} \quad \text{and} \quad \{\varnothing, \{b\}, X\},
\]

and these two topologies are incomparable. Their intersection is the indiscrete topology, which is not \(T_0\). There is no coarsest \(T_0\) topology on this set. The generated topology is the smallest topology containing a fixed family, not the smallest topology satisfying an arbitrary predicate.

**Worked example.** On \(X = \{a,b,c\}\) with particular point \(a\), the subbasis

\[
\mathcal{S} = \{\{a,b\}, \{a,c\}\}
\]

has finite intersections \(X\), \(\{a\}\), \(\{a,b\}\) and \(\{a,c\}\), and its generated topology is

\[
\{\varnothing, \{a\}, \{a,b\}, \{a,c\}, X\}.
\]

This is the particular point topology \(\tau_a\). It is not the discrete topology, because \(\{b\}\) is not open. The set \(\{b\}\) is not open for a concrete reason: it does not contain \(a\) and it is not empty.

## Comparing topologies

If \(\tau_1\) and \(\tau_2\) are topologies on the same set \(X\) and \(\tau_1 \subseteq \tau_2\), then \(\tau_1\) is **coarser** than \(\tau_2\), and \(\tau_2\) is **finer** than \(\tau_1\). The discrete topology is the finest topology on \(X\), and the indiscrete topology is the coarsest. Two topologies need not be comparable.

The direction of the comparison controls which properties are easy. A map \(f : (X,\tau_X) \to (Y,\tau_Y)\) is continuous when \(f^{-1}(V) \in \tau_X\) for every \(V \in \tau_Y\). Making \(\tau_Y\) coarser removes open sets from the test, so continuity into a coarse codomain is easier. Making \(\tau_X\) finer adds open sets to the domain, so continuity out of a fine domain is also easier.

Compactness is a statement about open covers. A coarser topology has fewer open sets, hence fewer open covers, so compactness is easier to achieve. Connectedness is a statement about separating a space into two disjoint nonempty open sets. A coarser topology has fewer open sets, so separation is harder and connectedness is easier. The Hausdorff property is a statement about separating points by open sets. A finer topology has more open sets, so the Hausdorff property is easier to achieve. The same set can therefore be compact and connected in a coarse topology and Hausdorff in a fine one, which is why the choice of topology is a mathematical decision and not a convention.

**Example (counts).** On a set with \(n \ge 1\) points,

\[
|\tau_{\mathrm{disc}}| = 2^n, \qquad
|\tau_{\mathrm{ind}}| = 2, \qquad
|\tau_p| = |\tau^p| = 2^{n-1}+1.
\]

For \(n = 3\), the counts are \(8\), \(2\) and \(5\). The particular point topology sits strictly between the indiscrete and discrete topologies for \(n \ge 2\).

**Example (non-open set).** In \(\mathbb{R}\) with the usual topology, the interval \([0,1)\) is not open. The point \(0\) belongs to it, but every ball \((-\varepsilon,\varepsilon)\) about \(0\) contains negative numbers outside \([0,1)\). In the particular point topology on \(\{a,b,c\}\) with particular point \(a\), the set \(\{b,c\}\) is not open for the same kind of reason: it does not contain the particular point and it is not empty.

**Misconception.** A topology is not closed under arbitrary intersections, and a basis is not a topology. The family \(\{\{a\},\{b\}\}\) on \(\{a,b\}\) is a basis: it covers the set and the intersection condition is vacuous. It is not a topology, because \(\{a\} \cup \{b\} = \{a,b\}\) is missing, and it generates the discrete topology. Confusing a basis with the topology it generates loses exactly the unions that the topology adds.

## Connections and related ideas

A topology is the structure that continuity needs. The open-set definition of continuity, the subspace and product constructions, compactness and connectedness all use only membership in \(\tau\). A metric space is a topological space with extra structure, and the metric topology is generated by its open balls. The next concepts ask which properties survive a continuous map and which properties are preserved by the constructions that build new spaces from old ones.
