# Boolean satisfiability

Boolean satisfiability belongs to discrete_math.complexity. This lesson separates the idea into three question families: truth assignment, clause satisfaction count and 3-SAT instance. Each section names the object, shows the computation and states how to check the result.

## Truth assignment

The first family asks for truth assignment. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Clause satisfaction count

The second family asks for clause satisfaction count. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## 3-SAT instance

The third family asks for 3-SAT instance. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood boolean satisfiability, not just memorised a formula.

## Theorem (SAT is NP-complete, and 2-SAT is in P)

SAT, the set of satisfiable propositional formulas in conjunctive normal form, is NP-complete. Its restriction 2-SAT, where every clause has at most two literals, is decidable in polynomial time.

## Proof

SAT $\in\mathrm{NP}$ because a satisfying assignment is a certificate checked in linear time. NP-hardness is Cook–Levin: a nondeterministic machine running in time $t(n)$ accepts $x$ iff a tableau of $t(n)$ configurations can be filled consistently, and that tableau is encoded as a CNF of polynomial size. For 2-SAT, build the implication graph with an edge $\neg a\to b$ and $\neg b\to a$ for each clause $(a\vee b)$; the formula is satisfiable iff no variable lies in the same strongly connected component as its negation. Strongly connected components are computable in linear time by Tarjan's algorithm, giving a polynomial decision procedure.

## Worked example

Decide $(x\vee y)\wedge(\neg x\vee y)\wedge(\neg y\vee z)$.

**Step 1.** Implications: $(\neg x\to y)$, $(\neg y\to x)$, $(x\to y)$, $(\neg y\to\neg x)$, $(y\to z)$, $(\neg z\to\neg y)$.

**Step 2.** Set $y=1$. Then the first two clauses are satisfied, and the third forces $z=1$.

**Step 3.** No clause is violated, so $(x,y,z)=(0,1,1)$ satisfies the formula.

**Answer.** The formula is satisfiable, for example with $x=0$, $y=1$, $z=1$.

**Check.** Substituting gives $(0\vee1)=1$, $(1\vee1)=1$, $(0\vee1)=1$, all true. For contrast, $(x\vee y)\wedge(\neg x\vee y)\wedge(\neg y)$ is unsatisfiable because $\neg y$ forces $y=0$ and then the first two clauses force $x=1$ and $x=0$.

### Common mistake

Many learners assume every restriction of SAT is hard. 2-SAT is in P, Horn-SAT is in P, and only from 3-SAT upward does NP-completeness begin; the boundary is exactly the clause width.
