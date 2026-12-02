# Regular expressions and finite automata

Regular expressions and finite automata describe the same languages. A DFA can be converted to a regular expression by eliminating states, and a regular expression can be converted to an NFA.

## DFAs and regular languages

A deterministic finite automaton has one transition per state and letter. Its accepted language is regular. Counting accepted words of a fixed length is a path-counting problem on the transition graph.

## Counting words by length

Start with one path at the start state and propagate counts through the transitions. After the required number of letters, add the counts at accepting states. Summing over lengths gives the number of accepted words up to a bound.

## Membership tests

Run the DFA from the start state, following one transition per letter. The word is accepted exactly when the final state is accepting. This test is deterministic and takes time proportional to the word length.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (Kleene: regular expressions and finite automata agree)

A language is regular if and only if it is denoted by a regular expression built from $\varnothing$, $\varepsilon$, single letters, union, concatenation and Kleene star.

## Proof

One direction is structural: $\varnothing$ and $\varepsilon$ are recognised by trivial DFAs, a single letter by a two-state DFA, and the union, concatenation and star constructions build an NFA from NFAs for the parts, adding one new start state for the union and for the star and $\varepsilon$-edges for the concatenation. The other direction converts a DFA into a regular expression by eliminating states one at a time: when a state $k$ is removed, every pair $(i,j)$ gains the expression $R_{ij}\cup R_{ik}R_{kk}^*R_{kj}$, and the language is unchanged because every path through $k$ is replaced by a path that avoids it. After all interior states are gone only the start and accepting states remain.

## Worked example

Find a regular expression for binary strings with an even number of 1s.

**Step 1.** The DFA has states $e$ and $o$, with $e$ accepting; on 0 each state stays put, on 1 they swap.

**Step 2.** Reading a block of 0s keeps the parity, so $0^*$ may appear anywhere. A single 1 flips parity, and a pair of 1s with any number of 0s between restores it.

**Answer.** The language is $(0^*10^*1)^*0^*$.

**Check.** The word $1010$ matches $(0^*10^*1)$ once with the trailing $0^*$ taking the final zero: $1$, $0$, $1$, then $0$, so it has two 1s and is accepted. The word $110$ also matches, and the word $111$ does not, since it needs an even number of 1s.

### Common mistake

Writing $(0|1)^*1(0|1)^*1(0|1)^*$ as "two 1s" accepts words with three 1s as well, because the middle section may contain another 1. The star must be applied to a complete even block, not to the whole alphabet.
