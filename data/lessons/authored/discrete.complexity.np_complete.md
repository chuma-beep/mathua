# NP-complete problems

NP-complete problems belongs to discrete_math.complexity. This lesson separates the idea into three question families: certificate check, reduction direction and class membership. Each section names the object, shows the computation and states how to check the result.

## Certificate check

The first family asks for certificate check. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Reduction direction

The second family asks for reduction direction. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Class membership

The third family asks for class membership. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood np-complete problems, not just memorised a formula.

## Theorem (completeness transfers along polynomial reductions)

Let $L$ be NP-complete and let $L'$ be a language in NP with $L\le_p L'$. Then $L'$ is NP-complete.

## Proof

Membership $L'\in\mathrm{NP}$ is assumed. For hardness, take any $A\in\mathrm{NP}$. Since $L$ is NP-complete, $A\le_p L$ by a reduction $f$, and by hypothesis $L\le_p L'$ by a reduction $g$. The composite $g\circ f$ is computable in polynomial time because a polynomial-time function applied to a polynomially bounded string runs in polynomial time, and $x\in A\iff f(x)\in L\iff g(f(x))\in L'$. Hence $A\le_p L'$, and since $A$ was arbitrary, $L'$ is NP-hard; with membership this gives NP-completeness.

## Worked example

Independence number transfers from clique through the complement graph: $G$ has a clique of size $k$ exactly when $\overline G$ has an independent set of size $k$, because a set of vertices is pairwise adjacent in $G$ exactly when it is pairwise non-adjacent in $\overline G$. Building $\overline G$ takes $O(n^2)$ time, so CLIQUE $\le_p$ INDEPENDENT SET and INDEPENDENT SET is NP-complete.

Take $P_3$ with vertices $1,2,3$ and edges $\{12,23\}$. Its largest clique is $\{1,2\}$, of size 2. The complement has the single edge $\{13\}$, so $\{1,2\}$ and $\{2,3\}$ are independent sets of size 2 and no set of size 3 is independent.

**Answer.** $\omega(P_3)=2=\alpha(\overline{P_3})$, and INDEPENDENT SET is NP-complete by the transfer theorem.

**Check.** Enumerating all eight vertex subsets confirms the counts: the independent sets of $\overline{P_3}$ are $\varnothing,\{1\},\{2\},\{3\},\{1,2\},\{2,3\}$, so the maximum size is 2.

### Common mistake

A reduction proves hardness only in the direction $L\le_p L'$: showing $L'\le_p L$ says nothing about $L'$ being hard. A second mistake is concluding hardness without checking membership in NP, which is what separates NP-complete from NP-hard.
