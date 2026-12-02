# Logical Equivalence, De Morgan and Normal Forms

**Logical equivalence:** $P\equiv Q$ means $P$ and $Q$ agree in every row of their joint truth table. De Morgan's laws, $\lnot(p\land q)\equiv\lnot p\lor\lnot q$ and $\lnot(p\lor q)\equiv\lnot p\land\lnot q$, push negations onto literals. Implication and biconditional reduce the same way: $p\to q\equiv\lnot p\lor q$ and $p\leftrightarrow q\equiv(p\to q)\land(q\to p)$.

## Worked: De Morgan for AND

Compare the two sides row by row over $p,q$:
1. $\lnot(p\land q)$ is false in exactly one row: $p$ true and $q$ true.
2. $\lnot p\lor\lnot q$ is false exactly when both disjuncts fail, i.e. $p$ true and $q$ true, the same row.
3. True in the other three rows each, so both columns match everywhere.

So negating a conjunction flips it to a disjunction of negations, and dually for disjunctions.

## Worked: implication in CNF

Check where each side is false:
1. $p\to q$ is false in exactly one row: $p$ true, $q$ false.
2. $\lnot p\lor q$ fails exactly when $\lnot p$ and $q$ both fail: $p$ true, $q$ false, the same row.
3. $\lnot p\lor q$ is a disjunction of literals, hence already a CNF clause.

So $p\to q\equiv\lnot p\lor q$ is the CNF of the implication.

## Worked: biconditional as DNF

Find the rows where the biconditional is true:
1. $p\leftrightarrow q$ is true in two rows: both true, and both false.
2. Those rows give minterms $(p\land q)$ and $(\lnot p\land\lnot q)$, so $p\leftrightarrow q\equiv(p\land q)\lor(\lnot p\land\lnot q)$.
3. Grouping differently, the same table is $(p\to q)\land(q\to p)$: each implication kills one false row.

So the biconditional is both a conjunction of implications and a disjunction of agreement minterms.

## Theorem (De Morgan's laws for propositions)

$\neg(p\wedge q)\equiv\neg p\vee\neg q$ and $\neg(p\vee q)\equiv\neg p\wedge\neg q$.

## Proof

Two propositions are equivalent when they have the same truth value on every assignment. Evaluate both sides on the four assignments of $p,q$: when both are true the left of the first law is false and the right is false; when exactly one is true, one negated literal is true so the right is true while the conjunction is false and its negation true; when both are false the right is true and the left is true. The second law follows by substituting $\neg p,\neg q$ into the first and cancelling the double negations.

## Worked example

**Step 1.** Negate "the file is open and saved".

**Step 2.** The law gives "the file is not open or not saved".

**Step 3.** Test the case open but unsaved: the original is false, and the negation is true because "not saved" holds.

**Answer.** $\neg(\text{open}\wedge\text{saved})=\neg\text{open}\vee\neg\text{saved}$.

**Check.** The only row where the negated conjunction is false is open and saved, exactly where the original is true.

### Common mistake

Writing "not open and not saved", which is false when the file is open but unsaved.
