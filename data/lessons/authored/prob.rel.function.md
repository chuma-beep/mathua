# Reliability functions

A reliability function is the probability that a component performs its function for a stated period under stated conditions.

## Definition

Reliability at time \(t\) is the survival probability, so the two notions coincide for non-repairable components.

## Bath tub curve

Failure over a lifetime often combines infant mortality, a useful life and wear-out, giving a hazard that falls, stays flat and then rises.

## Design

Redundancy raises reliability at the cost of components, and the gain depends on the failure dependence between them.

To check your understanding, fix a mission time, name the early phase and add a redundant part.

Reliability is survival under a stated mission.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (path sets bound system reliability)

Let a coherent system have minimal path sets \(P_1,\dots,P_m\), where a path set is a set of components whose working guarantees that the system works, and minimal means that no proper subset is a path set. Let \(A_i\) be the event that component \(i\) works, with \(R_i=P(A_i)\), and assume the components are independent. Then
\[
\max_{1\le j\le m}\prod_{i\in P_j}R_i
\;\le\;R_{\text{sys}}\;\le\;
\sum_{j=1}^{m}\prod_{i\in P_j}R_i .
\]

## Proof

The system works exactly when at least one minimal path set is entirely working, so
\[
R_{\text{sys}}=P\left(\bigcup_{j=1}^{m}\left\{\text{every }i\in P_j\text{ works}\right\}\right).
\]
Independence makes the probability of each inner event \(\prod_{i\in P_j}R_i\). The union is at least as large as any one of its members, which gives the lower bound. The union is no larger than the sum of the probabilities of its members, which gives the upper bound. Both bounds are therefore consequences of monotonicity and the union bound, and neither needs the path sets to be disjoint.

## Worked example

A majority system of three independent components works when at least two work. Each component has reliability \(0.9\). Give the exact reliability and the path-set bounds.

The minimal path sets are \(\{1,2\}\), \(\{1,3\}\) and \(\{2,3\}\), each with reliability \(0.81\). Hence
\[
0.81\le R_{\text{sys}}\le 2.43.
\]
The exact value is the probability of at least two successes:
\[
R_{\text{sys}}=3(0.9)^{2}(0.1)+(0.9)^{3}=0.243+0.729=0.972.
\]

**Answer.** \(R_{\text{sys}}=0.972\), with path-set bounds \(0.81\le R_{\text{sys}}\le2.43\). The upper bound exceeds one and is truncated to one in practice.

**Check.** The complement is the event of at most one working component:
\[
(0.1)^{3}+3(0.9)(0.1)^{2}=0.001+0.027=0.028,
\]
and \(1-0.028=0.972\). The exact value lies inside the path-set bounds, as the theorem requires.

### Common mistake

The series and parallel formulas do not cover every system. A bridge network with five components is neither a series nor a parallel arrangement, and its reliability must be computed from its path sets or by conditioning on a component. Applying a series formula to a bridge underestimates reliability.
