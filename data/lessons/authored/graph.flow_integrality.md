# The integral flow theorem

When every capacity is an integer, a maximum flow can be chosen integral. The theorem is what makes flow algorithms combinatorial rather than continuous.

## Integral optima

If all capacities are integers, the maximum flow value is an integer and some maximum flow assigns an integer to every edge. The result follows from augmenting along paths with integral residual capacity.

## The cut value

The max-flow min-cut theorem identifies the maximum flow value with the minimum cut capacity. An integral cut capacity therefore forces an integral optimum, and a cut is a finite sum of integers.

## Total unimodularity

The incidence matrix of a directed graph is totally unimodular. Integer right-hand sides therefore give integral vertices of the flow polytope, which is the linear-programming explanation of the theorem.

To check your understanding, augment along a path, sum the cut capacities and write the incidence matrix.

Integer capacities guarantee an integer optimum, so no rounding step is ever needed.

## Theorem (integrality of network flows)

If all capacities are integers, a maximum flow taking integer values exists, because the augmenting-path algorithm augments by integer amounts; more generally the flow polytope has integral vertices whenever the constraint matrix is totally unimodular, which holds for network matrices.

## Proof

Every augmenting path has integer residual capacity equal to the minimum of integer capacities along it, so each augmentation changes the flow by an integer vector; starting from the zero flow, all iterates are integral. Termination follows because each augmentation increases the value by at least one and the value is bounded by the minimum cut. Total unimodularity of the incidence matrix gives the same conclusion from linear programming.

## Worked example

**Step 1.** Capacities 2.5 and 1.5 on a two-edge path.
**Step 2.** The maximum flow is 1.5, not an integer.
**Step 3.** Doubling all capacities to 5 and 3 gives maximum 3, and the halved flow 1.5 is integral for the halved problem.

**Answer.** Integrality holds for integer data only; capacities 2.5 give a fractional optimum.

**Check.** Scaling by 2 maps the fractional instance to an integral one with capacity 5 and 3 and flow 3, which halves back to 1.5.

### Common mistake

claiming integrality for arbitrary real capacities; the theorem needs integer (or rational, after scaling) data.
