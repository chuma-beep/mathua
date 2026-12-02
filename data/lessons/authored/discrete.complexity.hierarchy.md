# The time hierarchy theorem

The time hierarchy theorem says more time buys strictly more problems: if \(f\) is time constructible and grows fast enough, then \(\mathrm{DTIME}(f(n))\) is a proper subset of \(\mathrm{DTIME}(f(n)\log f(n))\).

## Diagonalisation

Enumerate machines and define a language that disagrees with machine \(i\) on input \(i\). The disagreement is built in, so no machine in the class decides the language.

## Time constructibility

The bound must be computable within the time it names, otherwise the simulating machine cannot budget its steps.

## Consequences

\(\mathrm{P}\ne\mathrm{EXP}\) follows immediately. The theorem does not separate P from NP because their gap is not known to be large enough.

To check your understanding, enumerate the machines, simulate within the bound and separate P from EXP.

The hierarchy theorem is the diagonal argument applied to running time. It proves separation by construction rather than by conjecture.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (space and time hierarchies are strict)

If $s$ is space-constructible and $s'(n)=o(s(n))$, then $\mathrm{SPACE}(s')\subsetneq\mathrm{SPACE}(s)$. Similarly, for time-constructible $t$ with $t'(n)\log t'(n)=o(t(n))$, $\mathrm{TIME}(t')\subsetneq\mathrm{TIME}(t)$.

## Proof

Diagonalisation. Enumerate deterministic machines with an extra input telling each machine its own index. Define a language $D$ that on input $\langle M\rangle$ simulates $M$ on $\langle M\rangle$ within the space or time budget $s$, and answers the opposite. The simulation overhead is a constant factor for space and a logarithmic factor for time, so $D$ is decidable within $s$ but differs from every machine running within $s'$ on at least one input. Hence $D\in\mathrm{SPACE}(s)\setminus\mathrm{SPACE}(s')$, and the inclusion is strict.

## Worked example

Derive the chain $\mathrm{L}\subseteq\mathrm{NL}\subseteq\mathrm{P}\subseteq\mathrm{NP}\subseteq\mathrm{PSPACE}$.

**Step 1.** $\mathrm{L}\subseteq\mathrm{NL}$ because a deterministic machine is a special case.

**Step 2.** $\mathrm{NL}\subseteq\mathrm{P}$ by Savitch: $\mathrm{NL}\subseteq\mathrm{SPACE}(\log^2 n)\subseteq\mathrm{P}$.

**Step 3.** $\mathrm{P}\subseteq\mathrm{NP}$ by ignoring the witness.

**Step 4.** $\mathrm{NP}\subseteq\mathrm{PSPACE}$ because a polynomial-space machine can enumerate every certificate.

**Step 5.** The space hierarchy theorem makes $\mathrm{L}\subsetneq\mathrm{PSPACE}$ strict, since $\log n=o(n)$.

**Answer.** At least one inclusion is strict; in fact $\mathrm{L}\subsetneq\mathrm{PSPACE}$ is strict by the hierarchy theorem, while $\mathrm{P}$ versus $\mathrm{NP}$ remains open.

**Check.** If all the middle inclusions were equalities, then $\mathrm{L}=\mathrm{PSPACE}$, contradicting strictness, so the chain cannot collapse everywhere.

### Common mistake

A hierarchy theorem proves strictness between resource bounds of different growth rates. It says nothing about $\mathrm{P}$ versus $\mathrm{NP}$, because that would need a time bound separation at the same polynomial scale, which diagonalisation inside P cannot deliver.
