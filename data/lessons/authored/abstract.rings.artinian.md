# Artinian rings

An Artinian ring satisfies the descending chain condition on ideals. In the commutative case it is a finite product of Artinian local rings.

## Definition

Every descending chain of ideals stabilises, which is the mirror image of the Noetherian condition.

## Structure

A commutative Artinian ring is a finite direct product of local Artinian rings.

## Examples

The quotient \(k[x]/(x^n)\) has dimension \(n\) and is Artinian.

To check your understanding, take a descending chain, factor the ring and compute the dimension.

Artinian rings are built from finitely many local pieces.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Artinian rings are Noetherian)

A commutative Artinian ring, satisfying the descending chain condition on ideals, is Noetherian, and every prime ideal is maximal.

## Proof

First show every prime is maximal: if $\mathfrak{p}$ is prime and not maximal, take $x \notin \mathfrak{p}$ with $(x) + \mathfrak{p} \ne R$; the chain $\mathfrak{p} + (x) \supseteq \mathfrak{p} + (x^2) \supseteq \cdots$ stabilises, giving $x^n(1 - rx) \in \mathfrak{p}$ and hence $1 - rx \in \mathfrak{p}$, contradicting the choice. For Noetherianity, the nilradical is nilpotent, the ring is a finite product of Artinian local rings, and each local Artinian ring has a finite composition series, so its ideals are finitely generated.

## Worked example

Check that $\mathbb{Z}_8$ is Artinian and find its ideals.

**Step 1.** The ideals are $(0)$, $(4)$, $(2)$, $(1)$.

**Step 2.** They form a chain under inclusion, so both chain conditions hold trivially.

**Step 3.** The unique prime is $(2)$, which is maximal.

**Answer.** $\mathbb{Z}_8$ is Artinian and Noetherian, with one prime ideal.

**Check.** The chain $(0) \subsetneq (4) \subsetneq (2) \subsetneq (1)$ is finite, so every descending chain of ideals stabilises in at most four steps.

### Counterexample

The implication reverses only in dimension zero, so the asymmetry between the conditions is real. In $k[x]$ the ideals $(x^n)$ form a strictly descending chain $(x) \supsetneq (x^2) \supsetneq \cdots$ that never stabilises, so $k[x]$ is not Artinian, while it is Noetherian because $k$ is a field and polynomial rings over Noetherian rings are Noetherian. Noetherian does not imply Artinian.
