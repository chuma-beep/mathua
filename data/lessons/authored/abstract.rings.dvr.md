# Discrete valuation rings

A discrete valuation ring is a local principal ideal domain with a valuation taking integer values. It has exactly one nonzero prime ideal.

## Valuation

The valuation sends a uniformiser to one and measures the order of vanishing.

## Ideals

Every nonzero ideal is a power of the maximal ideal, so the ring is a principal ideal domain.

## Residue field

The residue field is the quotient by the maximal ideal and can be any finite field.

To check your understanding, pick a uniformiser, list the powers and take the quotient.

A discrete valuation ring is the simplest local principal ideal domain.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Equivalent descriptions of a DVR)

A discrete valuation ring is a local principal ideal domain with a unique nonzero prime. Equivalently it is a Noetherian local domain whose maximal ideal is principal and nonzero, and every nonzero element is $u\pi^n$ with $u$ a unit and $\pi$ a uniformiser.

## Proof

In a DVR the valuation $v$ gives $R = \{x : v(x) \ge 0\}$ inside its fraction field, and the ideals are exactly $\{x : v(x) \ge n\}$, which are principal and chains. Conversely if $R$ is a Noetherian local domain with principal maximal ideal $(\pi)$, one shows every nonzero element is $u\pi^n$ by induction on the length of a factorisation, using that $\pi$ is prime because $R$ is a domain of dimension one; the exponent is the valuation.

## Worked example

Describe the DVR $\mathbb{Z}_{(p)}$.

**Step 1.** Its maximal ideal is $(p)$, principal, and the only nonzero prime.

**Step 2.** Every nonzero element is $p^n u$ with $u$ a unit.

**Step 3.** The valuation is the exponent of $p$ in the fraction.

**Answer.** $\mathbb{Z}_{(p)}$ is a DVR with uniformiser $p$ and residue field $\mathbb{F}_p$.

**Check.** The ideals are $(p^n)$, forming the chain $R \supsetneq (p) \supsetneq (p^2) \supsetneq \cdots$, exactly the valuation filtration.

### Counterexample

A principal maximal ideal alone does not make a DVR without the domain condition. In $k[x,y]/(x^2, xy)$ the maximal ideal $(x,y)$ is not principal, so the example does not apply; a sharper counterexample is $k[x]/(x^2)$, which is local with principal maximal ideal $(x)$ but has nilpotents, so it is not a domain and has no fraction field. The DVR description needs both Noetherian and domain.
