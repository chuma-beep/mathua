# Context-free grammars

Context-free grammars belongs to discrete_math.automata. This lesson separates the idea into three question families: derive string, parse-tree count and language membership. Each section names the object, shows the computation and states how to check the result.

## Derive string

The first family asks for derive string. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Parse-tree count

The second family asks for parse-tree count. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Language membership

The third family asks for language membership. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood context-free grammars, not just memorised a formula.

## Theorem (context-free languages are closed under union and concatenation, not intersection)

If $L_1$ and $L_2$ are context-free then $L_1\cup L_2$ and $L_1L_2$ are context-free; the class is not closed under intersection.

## Proof

Take grammars $G_1=(V_1,\Sigma,R_1,S_1)$ and $G_2=(V_2,\Sigma,R_2,S_2)$ with disjoint nonterminal sets and a fresh start symbol $S$. For the union add $S\to S_1\mid S_2$ and keep both rule sets; any derivation begins with one of the two alternatives and then uses only that grammar's rules. For the concatenation add $S\to S_1S_2$, which derives a word of $L_1$ followed by one of $L_2$. For non-closure, $L_1=\{a^nb^nc^m\}$ and $L_2=\{a^mb^nc^n\}$ are context-free, but $L_1\cap L_2=\{a^nb^nc^n\}$, which the pumping lemma for context-free languages excludes.

## Worked example

Build a grammar for $\{a^nb^n:n\ge1\}$ and derive $a^3b^3$.

**Step 1.** Rules $S\to aSb$ and $S\to ab$.

**Step 2.** Derivation: $S\Rightarrow aSb\Rightarrow aaSbb\Rightarrow aaabbb$.

**Answer.** The grammar $S\to aSb\mid ab$ generates exactly $\{a^nb^n:n\ge1\}$.

**Check.** The derivation uses $n-1$ applications of the recursive rule plus one of the base rule, so the word has $n$ $a$s followed by $n$ $b$s; conversely every word in the set has such a derivation by induction on $n$.

### Common mistake

Writing $S\to aSb\mid\varepsilon$ generates $\{a^nb^n:n\ge0\}$ including the empty word, which may or may not be wanted; more seriously, a grammar like $S\to aSb\mid aS\mid bS\mid\varepsilon$ generates far more than the $a^nb^n$ pattern because the extra alternatives destroy the matching.
