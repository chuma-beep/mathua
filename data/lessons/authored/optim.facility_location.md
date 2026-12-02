# Facility location

Facility location chooses which facilities to open and which open facility serves each customer. Opening costs are fixed, assignment costs are linear, and every customer must be served.

## The formulation

A binary variable opens a facility and a continuous variable assigns demand. The linking constraint forbids assignment to a closed facility, which is the only place the two variable types interact.

## The strength of the relaxation

The basic relaxation is weak because a customer can split demand across many facilities. Adding a constraint that each customer is assigned at least once, even though the demand is already covered, tightens the bound considerably.

## The uncapacitated case

Without capacity the problem is still NP-hard, but the LP relaxation often comes close to the integer optimum. That is why it is a standard benchmark for cut strength.

To check your understanding, open facilities with binaries, allow split demand and keep the problem NP-hard.

Facility location is a fixed-charge model whose relaxation is weak until the assignment constraints are reinforced.

## Worked example

Two clients at positions \(0\) and \(3\), two candidate facilities at the same positions, opening cost \(10\) each, assignment cost equal to distance.

**Step 1.** Open both facilities: cost \(20\), assignment cost \(0\), total \(20\).

**Step 2.** Open only the facility at \(0\): cost \(10\), and the client at \(3\) travels \(3\), total \(13\).

**Step 3.** Open only the facility at \(3\): cost \(10\), and the client at \(0\) travels \(3\), total \(13\).

**Answer.** The optimum is one facility, cost \(13\).

**Check.** No plan costs less: opening zero facilities serves no client, and the two-facility plan costs \(20\).

## Derivation

The uncapacitated facility location problem is
\[
\min \sum_j f_j y_j + \sum_{i,j} c_{ij} x_{ij} \quad \text{s.t.}\quad \sum_j x_{ij} = 1,\ x_{ij} \le y_j,\ x, y \in \{0,1\}.
\]
The LP relaxation drops the integrality of \(y\) and is usually fractional: a client can be split across facilities, so the bound is optimistic. The LP is still useful because its dual is a packing problem that yields a primal-dual approximation algorithm with a constant factor guarantee, and because it prunes a branch-and-bound tree. The problem is NP-hard, so no polynomial exact algorithm is expected.

### Common mistake

Assuming the nearest facility to each client is optimal. Opening a facility serves every client assigned to it, and a facility that is nearest to one client may be far from several others; the choice is global, not per client.
