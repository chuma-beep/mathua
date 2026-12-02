# Interval graphs

Interval graphs belongs to graph_theory.basics. This lesson separates the idea into three question families: interval representation, clique number and recognition. Each section names the object, shows the computation and states how to check the result.

## Interval representation

The first family asks for interval representation. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Clique number

The second family asks for clique number. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Recognition

The third family asks for recognition. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood interval graphs, not just memorised a formula.

## Theorem (interval graphs are perfect)

The intersection graph of a family of intervals on a line is an interval graph. Such a graph is chordal and perfect: $\chi(G)=\omega(G)$, and the greedy colouring that orders intervals by left endpoint uses exactly $\omega$ colours.

## Proof

Order the intervals by left endpoint and colour greedily. When an interval is reached, its already-coloured neighbours are exactly the intervals containing its left endpoint, and they form a clique because they all contain that point, so at most $\omega-1$ colours are forbidden and one of $\omega$ is free. Hence $\chi\le\omega$, while $\omega\le\chi$ always holds, giving equality. Chordality follows because a cycle of length at least four has a chord in any interval representation.

## Worked example

Colour the intervals $[1,3]$, $[2,4]$, $[5,6]$.

**Step 1.** Order by left endpoint: $[1,3]$, $[2,4]$, $[5,6]$.

**Step 2.** The first two overlap, so the second takes a new colour; the third starts after both end.

**Step 3.** Two colours suffice, and the clique $\{[1,3],[2,4]\}$ has size 2.

**Answer.** $\chi=\omega=2$, so the graph is 2-colourable and the greedy order attains the optimum.

**Check.** At the start of $[5,6]$ no earlier interval contains 5, so no colour is forbidden there, consistent with the clique number 2.

### Common mistake

Colouring by right endpoints; the left-endpoint order is what makes the forbidden colours a clique.
