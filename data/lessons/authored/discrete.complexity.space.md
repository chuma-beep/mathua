# Space complexity

Space complexity counts the working tape cells a Turing machine uses. PSPACE collects the problems solvable in polynomial space, and it contains NP because a polynomial computation cannot write down more than polynomially many configurations.

## The resource

A machine's space is the number of tape cells it visits, excluding the read-only input. Reusing cells is allowed, so the count is the maximum over the run.

## Inclusions

\(\mathrm{P}\subseteq\mathrm{NP}\subseteq\mathrm{PSPACE}\). The second inclusion holds because a polynomial-time computation touches only polynomially many cells.

## Savitch's theorem

Nondeterministic polynomial space equals deterministic polynomial space, so PSPACE is closed under nondeterminism in a way NP is not known to be.

To check your understanding, count working cells, place P inside NP and square the space.

Space is a more forgiving resource than time because configurations can be reused. That is why PSPACE contains NP and why Savitch can remove nondeterminism.

## Theorem (Savitch: NSPACE(s) ⊆ SPACE(s²))

If a language is decided by a nondeterministic machine using space $s(n)\ge\log n$, then it is decided by a deterministic machine using space $O(s(n)^2)$.

## Proof

Let $G$ be the configuration graph of the nondeterministic machine on input $x$; it has at most $2^{O(s)}$ vertices, each describable in $O(s)$ bits. Acceptance means a path from the start configuration to an accepting one, and by the standard bound such a path can be taken of length at most $2^{O(s)}$. Define $\mathrm{REACH}(c_1,c_2,k)$ to mean there is a path of length at most $2^k$ from $c_1$ to $c_2$. The recursion guesses a midpoint $c_m$ and checks $\mathrm{REACH}(c_1,c_m,k-1)$ and $\mathrm{REACH}(c_m,c_2,k-1)$, reusing the same memory for the second call after the first returns. Each configuration and midpoint costs $O(s)$ bits, the recursion depth is $O(s)$, and the stack of midpoints costs $O(s^2)$ in total.

## Worked example

Take $s(n)=\log n$ and $n=1024$, so $s=10$ bits.

**Step 1.** Configurations number at most $2^{10}=1024$, and the path length bound is $2^{10}$.

**Step 2.** Savitch's recursion needs $O(s^2)=100$ bits of memory instead of the $2^{10}$ configurations a breadth-first search would store.

**Answer.** NL is contained in SPACE($\log^2 n$), which is why $\mathrm{NL}\subseteq\mathrm{P}$.

**Check.** Breadth-first search over 1024 configurations stores the whole frontier, about $10^3$ bits; the recursive midpoint method stores a stack of 10 midpoints of 10 bits each, confirming the quadratic rather than exponential saving.

### Common mistake

Savitch's theorem squares the space, it does not remove nondeterminism for free: NPSPACE = PSPACE, but NP versus P remains open because time is not squared by this argument.
