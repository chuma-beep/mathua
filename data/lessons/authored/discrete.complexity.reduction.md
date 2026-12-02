# Polynomial-time reductions

Polynomial-time reductions belongs to discrete_math.complexity. This lesson separates the idea into three question families: map instance, preserve yes or no and compose reductions. Each section names the object, shows the computation and states how to check the result.

## Map instance

The first family asks for map instance. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Preserve yes or no

The second family asks for preserve yes or no. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Compose reductions

The third family asks for compose reductions. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood polynomial-time reductions, not just memorised a formula.

## Theorem (polynomial-time reductions compose)

If $A\le_p B$ and $B\le_p C$ then $A\le_p C$, and if $C$ is decidable in polynomial time then so is $A$.

## Proof

Let $f$ reduce $A$ to $B$ and $g$ reduce $B$ to $C$, both computed in polynomial time. Then $x\in A\iff f(x)\in B\iff g(f(x))\in C$, so $g\circ f$ is a reduction from $A$ to $C$. Its running time is polynomial because a polynomial composed with a polynomial is a polynomial: if $f$ runs in $n^c$ steps and $g$ in $m^d$ steps, then $g(f(x))$ runs in $(n^c)^d=n^{cd}$ steps plus the cost of $f$. For decidability, run the decision procedure for $C$ on $g(f(x))$; a polynomial-time procedure composed with polynomial-time reductions is again polynomial.

## Worked example

Reduce 3-SAT to CLIQUE. Given a formula with clauses $C_1,\dots,C_k$ over literals, build a graph with one vertex per literal occurrence and an edge between two occurrences when they lie in different clauses and are not complementary.

For $(x_1\vee x_2\vee x_3)\wedge(\neg x_1\vee x_2\vee x_4)$, the vertex set has six entries.

**Step 1.** Edges join occurrences in different clauses unless they are $x_i$ and $\neg x_i$: for instance $x_1$ in $C_1$ joins $x_2$ and $x_4$ in $C_2$, but not $\neg x_1$.

**Step 2.** A $k$-clique picks one literal per clause, consistently, which is exactly a satisfying assignment: choose $x_2$ from both clauses.

**Step 3.** The construction is linear in the formula size, so $3\text{-SAT}\le_p \text{CLIQUE}$.

**Answer.** The formula is satisfiable with $x_2=1$, and the clique $\{x_2,x_2\}$ has size $2=k$.

**Check.** Setting $x_2=1$ satisfies both clauses; the alternative clique $\{x_3,x_4\}$ with $x_3=x_4=1$ also works, confirming that cliques of size $k$ correspond to satisfying assignments.

### Common mistake

Reducing in the wrong direction proves nothing about hardness. To show a new problem $X$ is hard you must reduce a known hard problem to $X$ ($3\text{-SAT}\le_p X$), not $X$ to $3\text{-SAT}$.
