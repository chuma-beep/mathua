# The Cook-Levin theorem

The Cook-Levin theorem belongs to discrete_math.complexity. This lesson separates the idea into three question families: tableau size, clause count and reduction gadget. Each section names the object, shows the computation and states how to check the result.

## Tableau size

The first family asks for tableau size. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Clause count

The second family asks for clause count. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Reduction gadget

The third family asks for reduction gadget. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the cook-levin theorem, not just memorised a formula.

## Theorem (Cook–Levin: SAT is NP-hard)

For every language $L\in\mathrm{NP}$ there is a polynomial-time computable map $x\mapsto\varphi_x$ such that $x\in L$ iff $\varphi_x$ is satisfiable.

## Proof

Let $M$ be a nondeterministic Turing machine deciding $L$ in time $p(n)$ with $p$ a polynomial. A computation is a $p(n)\times p(n)$ tableau whose cell $(i,j)$ holds a tape symbol or a state-symbol pair. The formula uses variables $x_{i,j,\sigma}$ for each cell and symbol, and asserts: (1) each cell holds exactly one symbol, (2) row 0 encodes the input, (3) each row follows from the previous by a legal transition, including the head moving by at most one cell, and (4) some cell in the final row holds the accepting state. Each condition is a conjunction of clauses over a constant-size window, so the total number of clauses is $O(p(n)^2)$ and the formula is built in polynomial time. A satisfying assignment is exactly an accepting computation, so satisfiability is equivalent to $x\in L$.

## Worked example

Suppose the machine runs in $t(n)=n^2$ steps on inputs of length $n$.

**Step 1.** The tableau has $n^2$ rows and $n^2+1$ columns.

**Step 2.** The cell variables number about $(n^2)(n^2)(|\Gamma|+1)=O(n^4)$.

**Step 3.** The transition clauses are $O(n^4)$ in number, each of constant size, so the formula has size $O(n^4)$.

**Answer.** For $n=10$ the tableau is $100\times101$, about $10^4$ cells and around $10^4$ clauses: polynomial, not exponential.

**Check.** Naively enumerating all computations would need $|Q|^{n^2}$ branches, which is exponential; the tableau is what turns that search into a single satisfiability question of polynomial size.

### Common mistake

Believing the tableau must be exponential because a nondeterministic machine has exponentially many branches. The tableau records one branch, and the formula existentially quantifies over which branch it is, which is why its size stays polynomial.
