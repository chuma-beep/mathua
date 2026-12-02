# Pushdown automata

Pushdown automata belongs to discrete_math.automata. This lesson separates the idea into three question families: stack operation, acceptance and state-stack trace. Each section names the object, shows the computation and states how to check the result.

## Stack operation

The first family asks for stack operation. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Acceptance

The second family asks for acceptance. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## State-stack trace

The third family asks for state-stack trace. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood pushdown automata, not just memorised a formula.

## Theorem (pushdown automata recognise the context-free languages)

A language is context-free if and only if it is accepted by some pushdown automaton.

## Proof

Given a grammar in Greibach normal form, where every rule has the shape $A\to aBC\cdots$, a PDA with one state simulates a leftmost derivation: it reads the terminal $a$ and replaces the top nonterminal by the right-hand side, pushing symbols in reverse order so the leftmost is on top. Acceptance by empty stack then corresponds to a complete derivation. Conversely, from a PDA one constructs a grammar whose nonterminals are triples $(p,A,q)$, meaning "from state $p$ with $A$ on top, reach state $q$ having popped $A$", and whose rules encode the machine's moves; this is the standard triple construction.

## Worked example

Design a PDA for $\{a^nb^n:n\ge1\}$ and run it on $aabb$.

**Step 1.** States $q_0$ (reading $a$s), $q_1$ (reading $b$s), $q_2$ (accept). Stack alphabet $\{A,Z\}$ with $Z$ the bottom marker.

**Step 2.** In $q_0$ on $a$ with any top: push $A$ and stay. On $b$ with $A$ on top: pop and go to $q_1$.

**Step 3.** In $q_1$ on $b$ with $A$ on top: pop and stay. On $\varepsilon$ with $Z$ on top: go to $q_2$.

**Step 4.** Run $aabb$: push $A$ twice ($AAZ$), then $b$ pops one ($AZ$), the next $b$ pops one ($Z$), and the $\varepsilon$-move reaches $q_2$.

**Answer.** The machine accepts $aabb$ with empty usable stack above the marker.

**Check.** The word $aab$ leaves $AZ$ after the single $b$, so the final move requires the marker on top and is impossible; the word $abb$ fails earlier because the first $b$ arrives in $q_0$ only if an $A$ is on top, which it is, but then the second $b$ finds $Z$ and gets stuck exactly one symbol early.

### Common mistake

A PDA recognises $\{ww\}$ but not $\{ww^R\}$'s complement by stack alone, and it cannot compare three counts at once; a stack has one end, so $\{a^nb^nc^n\}$ is out of reach. Assuming a PDA can count two independent quantities is the standard error.
