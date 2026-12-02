# Decidable and undecidable languages

Decidable and undecidable languages belongs to discrete_math.automata. This lesson separates the idea into three question families: classify language, reduction direction and closure property. Each section names the object, shows the computation and states how to check the result.

## Classify language

The first family asks for classify language. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Reduction direction

The second family asks for reduction direction. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Closure property

The third family asks for closure property. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood decidable and undecidable languages, not just memorised a formula.

## Theorem (the acceptance problem for DFAs is decidable)

The language $A_{DFA}=\{\langle M,w\rangle: M \text{ is a DFA accepting } w\}$ is decidable.

## Proof

Give the following algorithm, which always halts: check that the input encodes a DFA and a word, simulate $M$ on $w$ for exactly $|w|$ steps, and accept if the final state lies in $F$. The simulation is deterministic and each step is a table lookup, so it terminates after $|w|$ steps; the machine has finitely many states and a finite table, so the checks on the encoding are also finite. Therefore a Turing machine decides $A_{DFA}$, which is the definition of decidability.

## Worked example

Decide whether the three-state DFA over $\{0,1\}$ with states $q_0,q_1,q_2$, start $q_0$, accepting $\{q_2\}$ and transitions $q_0\xrightarrow{0}q_0$, $q_0\xrightarrow{1}q_1$, $q_1\xrightarrow{0}q_2$, $q_1\xrightarrow{1}q_0$, $q_2\xrightarrow{0}q_2$, $q_2\xrightarrow{1}q_1$ accepts $w=0101$.

**Step 1.** $q_0\xrightarrow{0}q_0$.

**Step 2.** $q_0\xrightarrow{1}q_1$.

**Step 3.** $q_1\xrightarrow{0}q_2$.

**Step 4.** $q_2\xrightarrow{1}q_1$.

**Answer.** The run ends in $q_1\notin\{q_2\}$, so the word is rejected; the decision procedure halts after four steps.

**Check.** The same machine accepts $010$ (ending in $q_2$) and accepts $110$ (run $q_0,q_1,q_0,q_2$), which shows the decision is not trivial and depends on the whole word.

### Common mistake

Decidability is about an algorithm that always halts, not about knowing the answer. A procedure that simulates a non-deterministic machine by trying all runs may not terminate if runs can be infinite, which is why the DFA case, with exactly $|w|$ steps, is decidable in a way that the Turing machine case is not.
