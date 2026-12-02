# Tautologies, contradictions and contingencies

Every formula in \(n\) variables has a truth table with \(2^n\) rows, and the formula falls into exactly one of three classes depending on which rows satisfy it: **tautology** if all of them do, **contradiction** if none does, and **contingent** if some do and some do not.

## The three classes

The classes are exhaustive and exclusive: a formula cannot be both satisfied by every row and by none, so classifying it is a matter of counting the satisfied rows. The empty distinction is worth stating: a contradiction is not the same as a false statement under one assignment, and a tautology is not simply true under the assignment a learner happened to try.

Two formulas are logically equivalent exactly when their biconditional is a tautology, which is why classification is the tool behind equivalence.

## Deciding by truth table

Write a column for each subformula, then fill the rows. For \((p \land q) \to p\), the antecedent \(p \land q\) is true only in the row where both are true, and \(p\) is true there, so the implication is true in all four rows: a tautology.

For \(p \land \lnot p\), no row makes both conjuncts true, so the formula is false in all four rows: a contradiction. For \(p \to q\), the implication fails only in the row \(p\) true, \(q\) false, so the other three satisfy it: contingent.

## Why the classification matters

Classification turns several questions into one. Asking whether a formula is a tautology, whether its negation is a contradiction, and whether it is implied by the empty set of premises are the same question about the same column of the table.

It also separates two claims that sound alike: "true in this instance" is a statement about a row, and "true in every row" is the classification. A learner who checks one row has checked an instance, not the formula.

## Theorem (a formula is satisfiable exactly when some assignment satisfies all its clauses)

A propositional formula $F$ in conjunctive normal form is satisfiable if and only if there is an assignment of truth values to its variables under which every clause contains a true literal.

## Proof

$F$ is a conjunction of clauses $C_1\wedge\cdots\wedge C_m$, and a conjunction is true exactly when each conjunct is true. A clause is a disjunction, true exactly when some literal in it is true. Hence $F$ is true under $v$ precisely when every clause has at least one literal true under $v$. Since the truth table is finite, satisfiability can be decided by inspecting all $2^n$ assignments, so the problem is decidable; no efficient method is known, and the question whether one exists is the P versus NP problem.

## Worked example

Test $F = (p\vee q)\wedge(\neg p\vee r)\wedge(\neg q\vee\neg r)$.

**Step 1.** Try $p = 1$, $q = 0$: clause 1 is true via $p$; clause 2 needs $r$, so set $r = 0$ to test the other option first.

**Step 2.** With $p=1,q=0,r=0$: clause 2 is false, so flip $r$: $p=1,q=0,r=1$.

**Step 3.** Recheck all clauses: $(1\vee0)=1$, $(\neg1\vee1)=1$, $(\neg0\vee\neg1)=1$.

**Answer.** The formula is satisfiable, witnessed by $p=1$, $q=0$, $r=1$.

**Check.** No clause is violated, and assigning $q=1,r=1$ instead breaks the third clause, so the witness is not arbitrary.

### Common mistake

Confusing satisfiable with valid. The tautology $p\vee\neg p$ is valid and satisfiable, while $p\wedge\neg p$ is neither; a formula with no satisfying assignment is unsatisfiable, which is a stronger failure than merely being false somewhere.
