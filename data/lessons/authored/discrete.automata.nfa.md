# Nondeterministic finite automata

A nondeterministic finite automaton may have several transitions for one symbol and may change state without reading input. Determinisation turns it into an equivalent DFA.

## States and transitions

An NFA has a finite state set, an alphabet, a transition relation and a set of accepting states. A transition relation may offer zero, one or several next states. Epsilon edges allow a state change without consuming a letter.

## Subset construction

The subset construction starts from the epsilon closure of the start state. Each letter moves every state in the current subset and then closes the result under epsilon edges. The reachable subsets become the states of an equivalent DFA.

## Membership and epsilon closures

A string is accepted when some run ends in an accepting state. Simulating all runs at once means carrying a set of states and closing it after every letter. The epsilon closure is the set of states reachable by epsilon edges alone.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section so the three moves stay connected.

## Theorem (subset construction removes nondeterminism)

Every nondeterministic finite automaton with $n$ states and $\varepsilon$-transitions has an equivalent deterministic finite automaton with at most $2^n$ states.

## Proof

Let $N=(Q,\Sigma,\delta,q_0,F)$ with $\delta(q,a)\subseteq Q$. Build $D=(2^Q,\Sigma,\Delta,\{q_0\},F')$ where $\Delta(S,a)=\bigcup_{q\in S}\mathrm{cl}(\delta(q,a))$ and $\mathrm{cl}$ is the $\varepsilon$-closure, and $F'=\{S:S\cap F\ne\varnothing\}$. By induction on the length of $w$, the state of $D$ after reading $w$ is exactly the set of states $N$ can be in after reading $w$. Hence $D$ accepts $w$ iff that set meets $F$, which is precisely $N$'s acceptance condition, and the state set has at most $2^n$ elements.

## Worked example

Let $N$ accept binary words ending in $ab$, over the alphabet $\{a,b\}$, with states $0,1,2$: from $0$ the letter $a$ goes to $\{0,1\}$ and $b$ to $\{0\}$; from $1$ the letter $b$ goes to $\{2\}$; state $2$ accepts and has no outgoing edges.

**Step 1.** Start set $\{0\}$.

**Step 2.** On $a$: $\{0,1\}$. On $b$: $\{0\}$.

**Step 3.** From $\{0,1\}$ on $a$: $\{0,1\}$; on $b$: $\{0\}\cup\{2\}=\{0,2\}$.

**Step 4.** From $\{0,2\}$ on $a$: $\{0,1\}$ (state 2 has no edges); on $b$: $\{0\}$.

**Answer.** The reachable deterministic states are $\{0\}$, $\{0,1\}$ and $\{0,2\}$, with $\{0,2\}$ accepting; the words $ab$ and $aab$ both end in $\{0,2\}$.

**Check.** Reading $ab$ from $\{0\}$: $a$ gives $\{0,1\}$, $b$ gives $\{0,2\}$, which contains 2, so it is accepted, matching the direct nondeterministic run $0\xrightarrow{a}1\xrightarrow{b}2$. Reading $ba$ ends in $\{0,1\}$, not accepting, matching the absence of a run ending in 2.

### Common mistake

Forgetting the $\varepsilon$-closure before and after each transition produces a DFA that rejects words the NFA accepts. The closure must be applied to the set of states reached, not just checked once at the start.
