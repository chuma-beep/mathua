# The halting problem

The halting problem belongs to discrete_math.automata. This lesson separates the idea into three question families: diagonal argument, reduction and restricted decidable case. Each section names the object, shows the computation and states how to check the result.

## Diagonal argument

The first family asks for diagonal argument. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Reduction

The second family asks for reduction. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Restricted decidable case

The third family asks for restricted decidable case. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the halting problem, not just memorised a formula.

## Theorem (the halting problem is undecidable)

The language $H=\{\langle M,w\rangle: M \text{ halts on } w\}$ is not decidable.

## Proof

Suppose a Turing machine $D$ decides $H$. Build $D'$ which, on input $\langle M\rangle$, runs $D$ on $\langle M,\langle M\rangle\rangle$: if $D$ says "halts", $D'$ loops forever, and if $D$ says "does not halt", $D'$ halts. Now ask whether $D'$ halts on $\langle D'\rangle$. If it does, the definition of $D'$ makes it loop, a contradiction; if it does not, the definition makes it halt, again a contradiction. Hence no such $D$ exists, so $H$ is undecidable.

## Worked example

Show that "does $M$ print the word hello on some input?" is undecidable.

**Step 1.** Suppose a machine $E$ decides that question.

**Step 2.** Build a machine $F$ that, on input $\langle M,w\rangle$, first simulates $M$ on $w$ and, if $M$ halts, prints hello; if $M$ does not halt, $F$ never reaches the print.

**Step 3.** Then $E$ on $\langle F\rangle$ answers exactly whether $M$ halts on $w$.

**Answer.** Deciding the hello question would decide halting, which is impossible, so the hello question is undecidable.

**Check.** The reduction goes the right way: a decider for the new question yields a decider for halting, and since the latter is excluded, so is the former.

### Common mistake

Confusing "no algorithm decides it" with "we do not know the answer for a particular input". Individual instances are often easy; undecidability says no single procedure works for all instances. A second mistake is reducing in the wrong direction, using halting to "solve" the new problem rather than using the new problem to solve halting.
