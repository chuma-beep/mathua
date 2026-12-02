# Turing machines

Turing machines belongs to discrete_math.automata. This lesson separates the idea into three question families: transition, tape after steps and accept or reject. Each section names the object, shows the computation and states how to check the result.

## Transition

The first family asks for transition. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Tape after steps

The second family asks for tape after steps. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Accept or reject

The third family asks for accept or reject. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood turing machines, not just memorised a formula.

## Theorem (one tape simulates many with quadratic slowdown)

A Turing machine with $k$ tapes and time bound $t(n)$ can be simulated by a single-tape machine in time $O(t(n)^2)$.

## Proof

Store the $k$ tape contents on one tape separated by markers, with a marker for each head position encoded by marking the symbol under it. Each simulated step of the multi-tape machine requires the single machine to sweep from one end of the encoded tape to the other to update all heads, which takes $O(t(n))$ steps because after $t(n)$ steps no head has moved more than $t(n)$ cells. There are $O(t(n))$ simulated steps, so the total is $O(t(n)^2)$. The simulation reproduces the same sequence of configurations, so it accepts exactly the same words.

## Worked example

Simulating a two-tape machine that copies its input on tape 2 and compares, on input of length $n$.

**Step 1.** Encode the tapes as $\triangleright\,\#\,\text{tape}_1\,\#\,\text{tape}_2\,\#$, marking the scanned symbols.

**Step 2.** A simulated head move requires a sweep to find and move the marker for that tape: $O(n)$ steps.

**Step 3.** The copy and compare phase takes $O(n)$ simulated steps, each costing $O(n)$.

**Answer.** The single-tape simulation runs in $O(n^2)$ against $O(n)$ on two tapes, matching the quadratic bound.

**Check.** For $n=100$ the two-tape machine takes about 100 steps and the simulation about 10000, a factor $n$ worse, which is exactly the $t(n)^2$ prediction with $t(n)=n$.

### Common mistake

Assuming a single tape can do everything in the same time hides the factor $t(n)$. The classes P and NP are robust under this slowdown because a polynomial squared is still a polynomial, which is why the model choice does not matter for computability or for polynomial time.
