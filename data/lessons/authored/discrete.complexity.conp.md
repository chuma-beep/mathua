# coNP

coNP is the class of problems whose complements lie in NP. A no-instance of a coNP problem has a short certificate, just as a yes-instance of an NP problem does.

## The definition

\(L\in\mathrm{coNP}\) exactly when its complement is in NP. Tautology, the complement of satisfiability, is the standard complete example.

## Certificates

A coNP certificate refutes membership. For a tautology, a falsifying assignment would be such a certificate, and none exists.

## The open question

\(\mathrm{NP}=\mathrm{coNP}\) is open. If it held, every NP problem would have short certificates for no-instances as well.

To check your understanding, complement the language, refute membership and state NP versus coNP.

coNP is not the complement of NP as a set of languages; it is the class of complements. The asymmetry between yes and no certificates is the whole content of the definition.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (coNP is the class of complements of NP languages)

Define $\mathrm{coNP}=\{L:\overline L\in\mathrm{NP}\}$. Then $\mathrm{P}\subseteq\mathrm{NP}\cap\mathrm{coNP}$, and TAUT, the set of tautologies, is coNP-complete.

## Proof

If $L\in\mathrm{P}$ then $\overline L\in\mathrm{P}$ by swapping the accepting and rejecting states of the deciding machine, and $\mathrm{P}\subseteq\mathrm{NP}$, so $L$ lies in both classes. For completeness of TAUT, a formula $\varphi$ is unsatisfiable exactly when $\neg\varphi$ is a tautology, so the map $\varphi\mapsto\neg\varphi$ is a polynomial-time reduction from UNSAT to TAUT; since UNSAT is the complement of the NP-complete SAT, TAUT is coNP-hard, and TAUT itself lies in coNP because its complement is SAT.

## Worked example

Take $\varphi=(x)\wedge(\neg x)$ over one variable.

**Step 1.** Evaluate $\varphi$ at $x=0$: the second conjunct is false, so $\varphi=0$.

**Step 2.** Evaluate at $x=1$: the first conjunct is false, so $\varphi=0$.

**Step 3.** Hence $\varphi$ is unsatisfiable, and $\neg\varphi=\neg x\vee x$ is true at both assignments.

**Answer.** The instance belongs to UNSAT, and its image under the reduction belongs to TAUT.

**Check.** $\neg x\vee x$ has the truth table $1,1$, a tautology, matching Step 3. A formula in TAUT that is not trivially so is $(x\to y)\vee(y\to x)$, true in all four rows.

### Common mistake

coNP is not "the complement of NP" in the sense of being disjoint from it; P sits in both, and whether NP equals coNP is open. A second mistake is calling TAUT NP-complete: a tautology has no short certificate in the way a satisfiable formula has a satisfying assignment.
