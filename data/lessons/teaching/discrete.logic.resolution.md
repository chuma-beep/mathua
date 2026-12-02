# Resolution

## Clauses and Resolvents

Resolution works with clauses, which are disjunctions of literals. A literal is a variable or its negation. A formula in conjunctive normal form is a set of clauses that must all be true.

Two clauses can be resolved when one contains a variable and the other contains its negation. Delete the complementary pair and join the remaining literals to form the resolvent.

The resolvent is a logical consequence of the two parent clauses, so adding it preserves satisfiability.

## Deriving the Empty Clause

Repeated resolution is a complete refutation method for propositional logic. If a set of clauses is unsatisfiable, some sequence of resolutions derives the empty clause.

The empty clause represents a contradiction. Deriving it proves that the original formula has no satisfying assignment.

Unit resolution is the special case where one parent is a single literal, and it is often the fastest way to expose a contradiction.

## Reading a Refutation

Count the literals in a resolvent by adding the sizes of the parents and subtracting two for the complementary pair. A unit resolvent has one literal, and the empty resolvent has none.

When several pairs are complementary, resolve one pair at a time and keep track of the clauses produced. The order affects the length of the derivation but not whether a refutation exists.

Resolution is the basis of practical satisfiability solvers, which add heuristics for choosing the next pair.

## Theorem (resolution is sound and refutation-complete)

For a set of clauses in conjunctive normal form, the resolution rule, which from $(A\vee p)$ and $(B\vee\neg p)$ derives $(A\vee B)$, is sound: every model of the two parents satisfies the resolvent. Moreover, a clause set is unsatisfiable if and only if the empty clause can be derived by repeated resolution.

## Proof

Soundness: let $v$ be a model of both parents. If $v(p)=1$ then $v$ satisfies $B\vee\neg p$ only if it satisfies $B$, so it satisfies $A\vee B$; if $v(p)=0$ then $v$ satisfies $A\vee p$ only if it satisfies $A$. Either way $A\vee B$ holds.

Completeness is proved by induction on the number of variables: if the set is unsatisfiable, then setting the first variable to 0 and to 1 both give unsatisfiable restrictions, so by induction each yields the empty clause, and resolving the two derivations on that variable produces the empty clause. If the set is satisfiable, soundness forbids deriving the empty clause, so the two directions agree.

## Worked example

Refute $\{p\vee q,\ \neg p\vee r,\ \neg q\vee r,\ \neg r\}$.

**Step 1.** Resolve $p\vee q$ with $\neg p\vee r$ on $p$: get $q\vee r$.

**Step 2.** Resolve $q\vee r$ with $\neg q\vee r$ on $q$: get $r\vee r$, that is $r$.

**Step 3.** Resolve $r$ with $\neg r$: get the empty clause.

**Answer.** The empty clause is derived, so the clause set is unsatisfiable: no assignment satisfies all four clauses.

**Check.** Brute force: $\neg r$ forces $r=0$; then $\neg q\vee r$ forces $q=0$; then $p\vee q$ forces $p=1$; then $\neg p\vee r$ has both literals false, a contradiction.

### Common mistake

Resolving on two literals at once, or resolving clauses that share no complementary pair, produces a clause that is not a logical consequence; resolution is strictly pairwise on one variable. Dropping the requirement that the empty clause be reached turns a refutation into a mere derivation and proves nothing.
