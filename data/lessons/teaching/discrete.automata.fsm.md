# Finite State Machines

## States and Transitions

A finite state machine has a finite set of states, an input alphabet and a transition function that maps a state and an input symbol to a new state. Some states are designated as accepting.

The machine reads an input string one symbol at a time, starting in the start state. The string is accepted when the machine finishes in an accepting state.

The entire behaviour is determined by the transition table, so two machines are equivalent when their tables produce the same accept or reject answer for every string.

## Running a Machine

To run a machine, follow the arrow for each input symbol and record the state after every step. A common design counts positions modulo a fixed number, so the state after k steps is the starting state plus k modulo the modulus.

The number of states is fixed by the design, not by the length of the input. This is what separates finite automata from machines with unbounded memory.

Diagrams and tables are two views of the same transition function.

## Counting States and Strings

The product of two machines has one state for each pair of states, so its state count is the product of the two state counts. The number of strings of length n over an alphabet of size a is a to the power n.

Accepting counts depend on the transition structure. For a modulo counter with a single accepting state, exactly one residue class is accepted in each length.

These counts explain why finite automata are useful for pattern matching and protocol checking.

## Theorem (DFAs are closed under union, intersection and complement)

Let $M_1=(Q_1,\Sigma,\delta_1,q_1,F_1)$ and $M_2=(Q_2,\Sigma,\delta_2,q_2,F_2)$ be deterministic finite automata. Then there are DFAs with at most $|Q_1||Q_2|$ states recognising $L(M_1)\cup L(M_2)$, $L(M_1)\cap L(M_2)$ and $\Sigma^*\setminus L(M_1)$.

## Proof

Take the product automaton $M=(Q_1\times Q_2,\Sigma,\delta,(q_1,q_2),F)$ with $\delta((p,q),a)=(\delta_1(p,a),\delta_2(q,a))$. By induction on the input word, the state reached after reading $w$ is the pair of states the two machines reach, so $w$ is accepted exactly when the pair lies in $F$. Choosing $F=(F_1\times Q_2)\cup(Q_1\times F_2)$ gives the union and $F=F_1\times F_2$ gives the intersection. For the complement, keep $M_1$ and exchange accepting and non-accepting states; determinism is what makes this correct, since every word then has exactly one run and acceptance is decided by its final state alone.

## Worked example

Let $M_1$ accept binary words with an even number of 1s (states $e,o$, start $e$, accept $e$) and $M_2$ accept words ending in 0 (states $p,q$, start $p$, accept $q$). Test $w=1010$.

**Step 1.** Run $M_1$: $e\xrightarrow{1}o\xrightarrow{0}o\xrightarrow{1}e\xrightarrow{0}e$. Accepts.

**Step 2.** Run $M_2$: $p\xrightarrow{1}p\xrightarrow{0}q\xrightarrow{1}p\xrightarrow{0}q$. Accepts.

**Step 3.** In the product the run ends at $(e,q)$, which lies in $F_1\times F_2$ and in the union set.

**Answer.** $1010$ is accepted by both machines, so the product accepts it for union and intersection alike.

**Check.** The word $101$ ends in state $(o,p)$: $M_1$ rejects (odd) and $M_2$ rejects (ends in 1), so it is outside both the union and the intersection, as expected.

### Common mistake

Complementing by swapping states is valid only for deterministic automata. For an NFA a word may have several runs, and swapping accepting states accepts words that have a rejecting run somewhere, which is not the complement.
