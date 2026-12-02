# Valuation rings

Valuation rings studies a valuation measures the order of vanishing of an element at a prime. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The valuation of a power

The valuation of a power starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Additivity

Additivity carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The valuation ring

The valuation ring interprets the result and checks it against the definition. Compare with a second example and state what the answer means in valuation rings.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (Valuation rings and comparability)

A domain $R$ with fraction field $K$ is a valuation ring if for every nonzero $x \in K$, at least one of $x$ and $x^{-1}$ lies in $R$. Then the ideals of $R$ are totally ordered by inclusion, and $R$ is local.

## Proof

Take ideals $I, J$ and suppose $I \nsubseteq J$. Choose $a \in I \setminus J$. For $b \in J$, consider $b/a \in K$; by the valuation property either $b/a \in R$, giving $b \in (a) \subseteq I$, or $a/b \in R$, giving $a \in (b) \subseteq J$, contradicting the choice. So $J \subseteq I$ and the ideals are comparable. The nonunits then form an ideal, since the sum of two nonunits is a nonunit by comparability, and a ring whose nonunits form an ideal is local.

## Worked example

Check that $\mathbb{Z}_{(p)}$ is a valuation ring.

**Step 1.** Its fraction field is $\mathbb{Q}$.

**Step 2.** For a rational $x = p^k a/b$ with $a, b$ coprime to $p$, either $k \ge 0$, so $x \in \mathbb{Z}_{(p)}$, or $k < 0$, so $x^{-1} \in \mathbb{Z}_{(p)}$.

**Step 3.** The ideals are the powers of $(p)$, totally ordered.

**Answer.** $\mathbb{Z}_{(p)}$ is a discrete valuation ring and hence a valuation ring.

**Check.** The chain $(p) \supsetneq (p^2) \supsetneq \cdots$ is totally ordered, matching the theorem's conclusion.

### Counterexample

Not every local domain is a valuation ring, so the comparability condition is a real restriction. In the local ring $k[x,y]_{(x,y)}$ the ideals $(x)$ and $(y)$ are incomparable: neither contains the other, and neither $x/y$ nor $y/x$ lies in the ring. Local does not imply valuation, and the missing comparability is exactly what the extra axiom supplies.
