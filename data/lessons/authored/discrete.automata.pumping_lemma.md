# The pumping lemma for regular languages

The pumping lemma for regular languages belongs to discrete_math.automata. This lesson separates the idea into three question families: pumping length, decomposition and prove nonregular. Each section names the object, shows the computation and states how to check the result.

## Pumping length

The first family asks for pumping length. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Decomposition

The second family asks for decomposition. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Prove nonregular

The third family asks for prove nonregular. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood the pumping lemma for regular languages, not just memorised a formula.

## Theorem (pumping lemma for regular languages)

If $L$ is regular, there is a number $p$ such that every word $w\in L$ with $|w|\ge p$ can be written $w=xyz$ with $|xy|\le p$, $|y|\ge1$ and $xy^kz\in L$ for every $k\ge0$.

## Proof

Let $M$ be a DFA for $L$ with $p$ states. A word of length at least $p$ has a run visiting $p+1$ states, so some state repeats, say after reading $x$ and again after reading $xy$ with $y$ non-empty. The segment $y$ is a loop, so it can be traversed any number of times, including zero, without changing the final state; and since the repeat happens within the first $p$ steps, $|xy|\le p$. Hence every $xy^kz$ ends in the same accepting state as $w$.

## Worked example

Show that $L=\{0^n1^n:n\ge0\}$ is not regular.

**Step 1.** Suppose $L$ is regular with pumping length $p$, and take $w=0^p1^p\in L$.

**Step 2.** The lemma gives $w=xyz$ with $|xy|\le p$ and $|y|\ge1$, so $y$ consists only of $0$s, say $y=0^t$ with $t\ge1$.

**Step 3.** Pump with $k=2$: the word $xy^2z=0^{p+t}1^p$ has more $0$s than $1$s.

**Step 4.** That word is not in $L$, contradicting the lemma.

**Answer.** $L$ is not regular.

**Check.** The argument uses only the three conclusions of the lemma, so it applies to every candidate automaton; no finite machine can match an unbounded count against another.

### Common mistake

Choosing a decomposition yourself proves nothing: the lemma says some decomposition exists and you must show every admissible one fails. A second slip is pumping a word where $|xy|\le p$ forces $y$ to straddle both letters, which cannot happen here and must be justified rather than assumed.
