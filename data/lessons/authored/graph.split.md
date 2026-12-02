# Split graphs

Split graphs belongs to graph_theory.basics. This lesson separates the idea into three question families: partition, degree sequence and forbidden induced subgraph. Each section names the object, shows the computation and states how to check the result.

## Partition

The first family asks for partition. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Degree sequence

The second family asks for degree sequence. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Forbidden induced subgraph

The third family asks for forbidden induced subgraph. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood split graphs, not just memorised a formula.

## Theorem (split graphs)

A graph is split when its vertices partition into a clique and an independent set. Equivalently $G$ and its complement are both chordal, and equivalently the degree sequence satisfies the Hammer-Simeone condition for the split partition by descending degrees.

## Proof

If $V=C\cup I$ with $C$ a clique and $I$ independent, then any cycle of length at least 4 in $G$ using two vertices of $I$ has a chord from $C$, and the same holds in the complement with the roles exchanged, so both are chordal. Conversely, a chordal graph whose complement is chordal has no induced $2K_2$, $C_4$ or $C_5$, and those three forbidden induced subgraphs characterise split graphs.

## Worked example

**Step 1.** $K_3$ plus one pendant vertex attached to one clique vertex: $C=\{1,2,3\}$, $I=\{4\}$.
**Step 2.** This is split by construction.
**Step 3.** Its complement is a star $K_{1,3}$, which is a tree and hence chordal, confirming the criterion.

**Answer.** A split graph with clique number 3 and independence number 1.

**Check.** The complement has no cycle longer than 3, so it is chordal; the original has the triangle and the pendant vertex with no induced $C_4$.

### Common mistake

calling every chordal graph split; the path $P_4$ is chordal but its complement is again $P_4$, and $P_4$ is not split.
