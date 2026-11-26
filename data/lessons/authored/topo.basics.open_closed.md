# Open and closed sets

In a metric space \((X,d)\), openness is a statement about small balls around each point. Closedness is defined by taking complements. Neither word means what it does in everyday speech: a set can be both, and a set can be neither.

## Open Sets

Let \(B(x,r) = \{y \in X : d(x,y) < r\}\) be the open ball of radius \(r\) about \(x\).

**Definition.** A set \(U \subseteq X\) is open when every \(x \in U\) admits some \(r > 0\) with \(B(x,r) \subseteq U\).

The radius may depend on the point. In \((\mathbb{R}, |\cdot|)\), the interval \((0,1)\) is open: for \(x \in (0,1)\) take \(r = \min(x, 1-x)\), which is positive because \(x\) is neither endpoint. The whole space \(X\) and the empty set \(\varnothing\) are open. For \(X\) the ball of any radius about any point lies in \(X\); for \(\varnothing\) the condition is vacuous because there is no point to check.

**Proposition.** Arbitrary unions of open sets are open. Finite intersections of open sets are open.

*Proof.* Let \(\{U_i\}_{i \in I}\) be open and put \(U = \bigcup_i U_i\). If \(x \in U\), then \(x \in U_j\) for some \(j\). Since \(U_j\) is open there is \(r > 0\) with \(B(x,r) \subseteq U_j \subseteq U\), so \(U\) is open.

Now let \(U_1, \dots, U_n\) be open and put \(V = \bigcap_{k=1}^n U_k\). If \(x \in V\), for each \(k\) choose \(r_k > 0\) with \(B(x,r_k) \subseteq U_k\). Let \(r = \min(r_1, \dots, r_n)\), which is positive because the list is finite. Then \(B(x,r) \subseteq B(x,r_k) \subseteq U_k\) for every \(k\), hence \(B(x,r) \subseteq V\). \(\square\)

Finiteness is essential in the second statement. Each interval \((-1/n, 1/n)\) is open in \(\mathbb{R}\), but
\[
\bigcap_{n \ge 1} \left(-\tfrac{1}{n}, \tfrac{1}{n}\right) = \{0\},
\]
and \(\{0\}\) is not open: every ball about \(0\) contains points other than \(0\).

An equivalent formulation is often easier to use. A set \(U\) is open exactly when every point of \(U\) is the centre of a ball contained in \(U\), which is the same sentence with the quantifiers written in a different order.

## Closed Sets

**Definition.** A set \(F \subseteq X\) is closed when its complement \(X \setminus F\) is open.

For example \([0,1]\) is closed in \(\mathbb{R}\), because its complement \((-\infty,0) \cup (1,\infty)\) is a union of open intervals and therefore open.

**Proposition (sequential closedness).** In a metric space, \(F\) is closed if and only if every sequence in \(F\) that converges in \(X\) has its limit in \(F\).

*Proof.* Suppose \(F\) is closed and \((x_n)\) is a sequence in \(F\) with \(x_n \to x \in X\). If \(x \notin F\), then \(x\) lies in the open set \(X \setminus F\), so some ball \(B(x,r)\) is disjoint from \(F\). Convergence gives \(N\) with \(x_n \in B(x,r)\) for all \(n \ge N\), contradicting \(x_n \in F\). Hence \(x \in F\).

Conversely, suppose \(F\) contains every limit of a convergent sequence from \(F\). Let \(x \in X \setminus F\). If every ball about \(x\) met \(F\), we could choose \(x_n \in F \cap B(x, 1/n)\) for each \(n\); then \(d(x_n, x) < 1/n\) makes \(x_n \to x\), so \(x \in F\) by hypothesis, a contradiction. Therefore some ball about \(x\) misses \(F\) entirely, which places that ball inside \(X \setminus F\). Every point of \(X \setminus F\) is interior, so the complement is open and \(F\) is closed. \(\square\)

Taking complements turns the open-set proposition into its dual. Arbitrary intersections of closed sets are closed, and finite unions of closed sets are closed. The word "finite" moves with the operation: an arbitrary union of closed sets need not be closed. Each interval \([1/n, 1]\) is closed in \(\mathbb{R}\), but
\[
\bigcup_{n \ge 1} \left[\tfrac{1}{n}, 1\right] = (0,1],
\]
and \((0,1]\) is not closed because the sequence \(1/n\) lies in it and converges to \(0 \notin (0,1]\). Its complement \((-\infty, 0] \cup (1,\infty)\) also fails to be open at \(0\).

## Properties

Open and closed are independent labels, not opposites.

- In any metric space, \(\varnothing\) and \(X\) are both open and closed. The empty set is open by vacuity, and its complement \(X\) is open; the same argument with the two exchanged gives the other two facts.
- In the discrete metric, where \(d(x,y) = 1\) for \(x \ne y\), the ball \(B(x,1) = \{x\}\) lies inside every set containing \(x\), so every subset is open. Every subset is also closed, since its complement is another subset and therefore open.
- In \(\mathbb{R}\) with the usual metric, \([0,1)\) is neither open nor closed. It is not open because no ball about \(0\) stays inside it, and it is not closed because \(1\) is the limit of the sequence \(1 - 1/n\) inside the set but \(1 \notin [0,1)\).

The logical relations are worth stating separately, because a common error is to read "not open" as "closed":

\[
\text{open} \;\not\Rightarrow\; \text{closed}, \qquad
\text{closed} \;\not\Rightarrow\; \text{open}, \qquad
\text{neither} \;\not\Rightarrow\; \text{contradiction}.
\]

The two structural rules are the ones used constantly:

| Operation | Open sets | Closed sets |
| --- | --- | --- |
| Arbitrary union | open | not necessarily closed |
| Finite intersection | open | closed |
| Finite union | open | closed |
| Arbitrary intersection | not necessarily open | closed |

The two "not necessarily" entries come from the same counterexample seen from the two sides: \((-1/n, 1/n)\) are open with non-open intersection, and \([1/n, 1]\) are closed with non-closed union. A topology on an arbitrary set is exactly a choice of which subsets are declared open and satisfies the two open-set rules, together with \(\varnothing\) and \(X\); metric spaces are one way to produce such a choice, and the next concept replaces balls by open sets.
